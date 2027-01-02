package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestOfflinePaneCapabilities(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "pane-capabilities", "--json"}); err != nil || !json.Valid(out.Bytes()) {
		t.Errorf("missing pane capabilities JSON: %v %q", err, out)
	}
	want, err := json.Marshal(mod.PaneCapabilities())
	if err != nil || !bytes.Equal(bytes.TrimSpace(out.Bytes()), want) {
		t.Error("expected exact pane contract", err, out)
	}
	for _, part := range []string{`"version":1`, `"slots":[`, `"id":"files"`, `"label":"Project"`, `"dashboard_schema":2`, `"form_schema":1`} {
		if !strings.Contains(out.String(), part) {
			t.Errorf("missing %q", part)
		}
	}
	if strings.Contains(out.String(), `"form_schema":0`) {
		t.Error("zero form schema must be omitted")
	}
	out.Reset()
	if err := app.run([]string{"mod", "pane-capabilities"}); err != nil {
		t.Error("missing pane summary", err)
	}
	for _, line := range []string{"Pane contract v1", "Project (files)", "Comparison (agent)", "Status (status)", "Dashboard schema 2", "Form schema 1"} {
		if !strings.Contains(out.String(), line) {
			t.Errorf("missing %q in %q", line, out)
		}
	}
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.Contains(line, "Form schema") != strings.HasPrefix(line, "Status (status)") {
			t.Errorf("incorrect form eligibility %q", line)
		}
	}
	if files, err := os.ReadDir(os.Getenv("HOME")); err != nil || len(files) > 0 {
		t.Fatal("unexpected config write", files, err)
	}
}

func TestPaneCapabilitiesUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "ferro-tui mod pane-capabilities [--json]") {
		t.Error("missing help", err)
	}
	for _, args := range [][]string{{"mod", "pane-capabilities", "extra"}, {"mod", "pane-capabilities", "--json", "--json"}, {"mod", "pane-capabilities", "--verbose"}} {
		out.Reset()
		if err := app.run(args); err == nil || out.Len() != 0 {
			t.Errorf("accepted %q", args)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "pane-capabilities"}, {"mod", "pane-capabilities", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("lost output error %q: %v", args, err)
		}
	}
}
