package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type packPreflightOutput struct {
	Valid     *bool  `json:"valid"`
	Templates *int   `json:"templates"`
	Issue     string `json:"issue"`
}

func TestOfflinePackPreflight(t *testing.T) {
	const file = "private-pack.json"
	const templates = `[{"title":"Private title","view":[{"kind":"text","value":"Private note"}]},{"title":"Private checks","view":[{"kind":"button","action":"test"}]}]`
	const pack = `{"pack_version":1,"dashboard_schema":2,"templates":` + templates + `}`
	for _, tc := range []struct{ name, source, issue string }{
		{"versioned", pack, ""},
		{"legacy", templates, ""},
		{"unsupported", strings.Replace(pack, "version\":1", "version\":9", 1), "pack_version 1"},
		{"bad action", strings.Replace(pack, `"action":"test"`, `"action":"private-command"`, 1), "unknown dashboard action"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, out := testCLI(t)
			t.Chdir(t.TempDir())
			if err := os.WriteFile(file, []byte(tc.source), 0600); err != nil {
				t.Fatal(err)
			}
			valid := tc.issue == ""
			count := 0
			if valid {
				count = 2
			}
			for _, args := range [][]string{{"mod", "check-pack", file}, {"mod", "check-pack", file, "--json"}} {
				out.Reset()
				err := app.run(args)
				if (err == nil) != valid {
					t.Errorf("unexpected validation result for %q: %v", args, err)
				}
				if strings.Contains(strings.ToLower(out.String()), "private") || err != nil && strings.Contains(strings.ToLower(err.Error()), "private") {
					t.Fatal("report disclosed a path or private source")
				}
				if len(args) == 3 {
					want := "Valid dashboard pack · 2 templates"
					if !valid {
						want = "Invalid dashboard pack"
					}
					if !strings.Contains(out.String(), want) || !strings.Contains(out.String(), tc.issue) {
						t.Errorf("missing text summary or diagnostic: %q", out)
					}
				} else {
					var got packPreflightOutput
					decoder := json.NewDecoder(bytes.NewReader(out.Bytes()))
					decoder.DisallowUnknownFields()
					if !json.Valid(out.Bytes()) || decoder.Decode(&got) != nil || got.Valid == nil || *got.Valid != valid || got.Templates == nil || *got.Templates != count || !strings.Contains(got.Issue, tc.issue) || valid && strings.Contains(out.String(), `"issue"`) {
						t.Errorf("unexpected JSON report: %q", out)
					}
				}
				broken := app
				broken.out = closedModOutput{}
				if err := broken.run(args); !errors.Is(err, io.ErrClosedPipe) {
					t.Errorf("lost output failure for %q: %v", args, err)
				}
			}
			if data, err := os.ReadFile(file); err != nil || string(data) != tc.source {
				t.Fatal("source modified", err)
			}
			if entries, err := os.ReadDir("."); err != nil || len(entries) != 1 {
				t.Fatal("unexpected project write", err)
			}
			if entries, err := os.ReadDir(os.Getenv("HOME")); err != nil || len(entries) != 0 {
				t.Fatal("unexpected configuration write", err)
			}
		})
	}
}

func TestPackPreflightUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "mod check-pack FILE [--json]") {
		t.Errorf("missing help: %v", err)
	}
	for _, args := range [][]string{{"mod", "check-pack"}, {"mod", "check-pack", "--json"}, {"mod", "check-pack", ""}, {"mod", "check-pack", "--unknown"}, {"mod", "check-pack", "file.json", "extra"}, {"mod", "check-pack", "file.json", "--json", "--json"}} {
		out.Reset()
		if err := app.run(args); err == nil || out.Len() != 0 {
			t.Errorf("accepted %q", args)
		}
	}
}
