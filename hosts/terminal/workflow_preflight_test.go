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

type workflowCapabilityOutput struct {
	PackVersion  int    `json:"pack_version"`
	FormSchema   int    `json:"form_schema"`
	MaxBytes     int    `json:"max_bytes"`
	RenderAction string `json:"render_action"`
}

type workflowPreflightOutput struct {
	Valid  *bool  `json:"valid"`
	Fields *int   `json:"fields"`
	Issue  string `json:"issue"`
}

func TestOfflineWorkflowCapabilities(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "workflow-capabilities"}); err != nil || !strings.Contains(out.String(), "Workflow template v1") {
		t.Errorf("missing template summary %q, %v", out, err)
	}
	out.Reset()
	var got workflowCapabilityOutput
	want := workflowCapabilityOutput{1, 1, 16384, "render"}
	if err := app.run([]string{"mod", "workflow-capabilities", "--json"}); err != nil || json.Unmarshal(out.Bytes(), &got) != nil || got != want {
		t.Errorf("bad capabilities %q, %v", out, err)
	}
	for _, dir := range []string{".", os.Getenv("HOME")} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("unexpected writes", err)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "workflow-capabilities"}, {"mod", "workflow-capabilities", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("lost writer error: %v", err)
		}
	}
}

func TestOfflineWorkflowPreflight(t *testing.T) {
	const file = "private workflow.json"
	const source = `{"pack_version":1,"form_schema":1,"template":{"title":"Private brief","fields":[{"id":"owner","label":"Private owner","kind":"text"},{"id":"risk","label":"Risk","kind":"select","options":["Low","High"]}],"template":"Private review {owner} · {risk}","button":"Show brief"}}`
	for _, tc := range []struct {
		name, body string
		valid      bool
		fields     int
	}{
		{"valid", source, true, 2},
		{"unsupported", strings.Replace(source, `"pack_version":1`, `"pack_version":8`, 1), false, 0},
		{"malformed", `{"private-data":`, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, out := testCLI(t)
			t.Chdir(t.TempDir())
			if err := os.WriteFile(file, []byte(tc.body), 0600); err != nil {
				t.Fatal(err)
			}
			for _, args := range [][]string{{"mod", "check-workflow", file}, {"mod", "check-workflow", file, "--json"}} {
				out.Reset()
				err := app.run(args)
				if (err == nil) != tc.valid {
					t.Errorf("unexpected validation result: %v", err)
				}
				if strings.Contains(strings.ToLower(out.String()), "private") || err != nil && strings.Contains(strings.ToLower(err.Error()), "private") {
					t.Fatal("disclosed source data or path")
				}
				if len(args) == 3 {
					want := "Valid workflow template"
					if !tc.valid {
						want = "Invalid workflow template"
					}
					if !strings.Contains(out.String(), want) {
						t.Errorf("missing %q in %q", want, out)
					}
				} else {
					var got workflowPreflightOutput
					decoder := json.NewDecoder(bytes.NewReader(out.Bytes()))
					decoder.DisallowUnknownFields()
					if !json.Valid(out.Bytes()) || decoder.Decode(&got) != nil || got.Valid == nil || *got.Valid != tc.valid || got.Fields == nil || *got.Fields != tc.fields || tc.valid && strings.Contains(out.String(), `"issue"`) || !tc.valid && strings.TrimSpace(got.Issue) == "" {
						t.Errorf("invalid JSON report %q", out)
					}
				}
				broken := app
				broken.out = closedModOutput{}
				if err := broken.run(args); !errors.Is(err, io.ErrClosedPipe) {
					t.Errorf("lost writer error: %v", err)
				}
			}
			if data, err := os.ReadFile(file); err != nil || string(data) != tc.body {
				t.Fatal("modified source", err)
			}
			if files, err := os.ReadDir("."); err != nil || len(files) != 1 {
				t.Fatal("unexpected project writes", err)
			}
			if files, err := os.ReadDir(os.Getenv("HOME")); err != nil || len(files) != 0 {
				t.Fatal("unexpected configuration writes", err)
			}
		})
	}
}

func TestWorkflowPreflightUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "mod workflow-capabilities [--json]") || !strings.Contains(out.String(), "mod check-workflow FILE [--json]") {
		t.Error("missing workflow command help", err)
	}
	for _, args := range [][]string{
		{"mod", "workflow-capabilities", "extra"}, {"mod", "workflow-capabilities", "--json", "--json"},
		{"mod", "check-workflow"}, {"mod", "check-workflow", "--json"}, {"mod", "check-workflow", ""}, {"mod", "check-workflow", "--unknown"}, {"mod", "check-workflow", "file.json", "extra"}, {"mod", "check-workflow", "file.json", "--json", "--json"},
	} {
		out.Reset()
		if err := app.run(args); err == nil || out.Len() != 0 {
			t.Errorf("accepted %q", args)
		}
	}
}
