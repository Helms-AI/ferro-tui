package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/bundle"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

func testCLI(t *testing.T) (cli, *bytes.Buffer) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("PATH", t.TempDir())
	var out bytes.Buffer
	app := cli{out: &out}
	app.open = func(string, string, string, []runner.Command) error {
		t.Fatal("unexpected interactive launch")
		return nil
	}
	app.install = func(context.Context, string, func(string)) (bundle.Report, error) {
		t.Fatal("unexpected installation")
		return bundle.Report{}, nil
	}
	return app, &out
}

func TestHelpAndUsage(t *testing.T) {
	app, out := testCLI(t)
	for _, flag := range []string{"-h", "--help", "--version"} {
		out.Reset()
		if err := app.run([]string{flag}); err != nil || !strings.Contains(out.String(), "ferro-tui") {
			t.Fatalf("%s: %s %v", flag, out.String(), err)
		}
	}
	for _, args := range [][]string{{"missing/path"}, {"--unknown"}, {"setup", "extra"}, {"doctor", "private"}, {"actions", "--json", "--json"}, {"addon"}, {"addon", "install", "example/tools@main", "sample"}, {"addon", "list", "extra"}} {
		if err := app.run(args); err == nil {
			t.Fatalf("accepted %q", args)
		}
	}
}

func TestLaunchWorkspace(t *testing.T) {
	app, _ := testCLI(t)
	root := t.TempDir()
	t.Chdir(root)
	if err := os.Mkdir("a project", 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("file", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := app.run([]string{"file"}); err == nil {
		t.Fatal("opened file as project")
	}
	if err := os.Symlink("a project", "link"); err != nil {
		t.Fatal(err)
	}
	base, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ xdg, wantConfig, dir, wantDir string }{
		{"", filepath.Join(os.Getenv("HOME"), ".config", "ferro-tui"), "", base},
		{"relative", filepath.Join(os.Getenv("HOME"), ".config", "ferro-tui"), "link", filepath.Join(base, "a project")},
		{base, filepath.Join(base, "ferro-tui"), "a project", filepath.Join(base, "a project")},
	} {
		t.Setenv("XDG_CONFIG_HOME", tc.xdg)
		launched := false
		app.open = func(dir, config, bin string, extra []runner.Command) error {
			launched = true
			if dir != tc.wantDir || config != tc.wantConfig || len(extra) > 0 {
				t.Fatalf("unexpected workspace %s %s %v", dir, config, extra)
			}
			if expected, err := bundle.DefaultDir(); err == nil && expected != bin {
				t.Errorf("expected bin %q, got %q", expected, bin)
			}
			return nil
		}
		var args []string
		if tc.dir != "" {
			args = []string{tc.dir}
		}
		if err := app.run(args); err != nil || !launched {
			t.Fatalf("%q: %v", args, err)
		}
	}
}

func TestDoctorResolvesWithoutRunningTools(t *testing.T) {
	app, out := testCLI(t)
	for _, name := range []string{"ferro", "codex", "clang"} {
		if err := os.WriteFile(filepath.Join(os.Getenv("PATH"), name), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.run([]string{"doctor", "--json"}); err != nil {
		t.Fatal(err)
	}
	var report diagnostics
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Schema != 1 || len(report.Tools) != 9 || len(report.Providers) != 1 || report.Providers[0].ID != "codex" {
		t.Fatalf("diagnostics %s", out.String())
	}
	found := 0
	for _, item := range report.Tools {
		if item.Available {
			found++
			if item.Name != "ferro" || item.Path != filepath.Join(os.Getenv("PATH"), "ferro") {
				t.Fatal(item)
			}
		}
	}
	if found != 1 || len(report.Prerequisites) == 0 {
		t.Fatal(report)
	}
	out.Reset()
	if err := app.run([]string{"doctor"}); err != nil || !strings.Contains(out.String(), "ferro-tui setup") || !strings.Contains(out.String(), "Codex") {
		t.Fatalf("%v %s", err, out.String())
	}
}

func TestPublicActionsIgnorePrivateData(t *testing.T) {
	app, out := testCLI(t)
	dir := filepath.Join(os.Getenv("HOME"), ".config", "ferro-tui", "addons")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "secret.json"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := app.run([]string{"actions", "--json"}); err != nil {
		t.Fatal(err)
	}
	var report actionList
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Schema != 1 || len(report.Actions) == 0 || report.Actions[0].ID != "check" || !strings.Contains(out.String(), `"program":"ferro"`) || strings.Contains(out.String(), "secret") {
		t.Fatal(out.String())
	}
	if err := app.run([]string{"addon", "list"}); err == nil {
		t.Fatal("ignored invalid private manifest")
	}
}

func TestSetupAndEmptyAddons(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"addon", "list"}); err != nil || !strings.Contains(out.String(), "No private") {
		t.Fatal(err, out.String())
	}
	bin, err := bundle.DefaultDir()
	if err != nil {
		t.Skip("no local archive set")
	}
	app.install = func(_ context.Context, path string, observe func(string)) (bundle.Report, error) {
		if path != bin {
			t.Fatalf("wrong installation path %q", path)
		}
		observe("Preparing")
		return bundle.Report{Installed: []string{"ferro"}, Unsupported: []string{"ferro-designer"}}, nil
	}
	out.Reset()
	if err := app.run([]string{"setup"}); err != nil || !strings.Contains(out.String(), "Preparing") || !strings.Contains(out.String(), "ferro-designer") {
		t.Fatal(err, out.String())
	}
}

func TestDoctorGroupsBundledPaths(t *testing.T) {
	app, out := testCLI(t)
	dir, err := bundle.DefaultDir()
	if err != nil {
		t.Skip("no bundle for this host")
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ferro", "ferro-acp"} {
		if err = os.WriteFile(filepath.Join(dir, name), []byte("fixture"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err = app.run([]string{"doctor"}); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), "/share/ferro-tui/") != 1 || strings.Count(out.String(), "  Bundled\n") != 2 {
		t.Fatal(out.String())
	}
}

func TestBrokenAddonDoesNotPreventLaunch(t *testing.T) {
	app, out := testCLI(t)
	c, err := configDir()
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(c, "addons")
	if err = os.MkdirAll(filepath.Join(dir, "bin"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "fault.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	opened := false
	app.open = func(_, _, _ string, commands []runner.Command) error {
		opened = true
		if len(commands) != 0 {
			t.Error("loaded invalid tool")
		}
		return nil
	}
	if err = app.run([]string{t.TempDir()}); err != nil || !opened || !strings.Contains(out.String(), "fault.json") {
		t.Fatal("workspace unavailable or missing file-specific warning", err, out.String())
	}
}
