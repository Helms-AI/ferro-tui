package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

func TestOfflineModCommands(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"mod", "capabilities", "--json"}); err != nil || !json.Valid(out.Bytes()) || !strings.Contains(out.String(), "run.test") {
		t.Errorf("capabilities: %v %s", err, out)
	}
	for _, args := range [][]string{{"mod", "check"}, {"mod", "check", "--json"}, {"mod", "capabilities", "junk"}, {"mod", "add"}, {"mod", "check", "mod.json", "foo"}, {"mod", "check", "mod.json", "--json", "--json"}} {
		if err := app.run(args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	const valid = `{"schema_version":1,"id":"tip","menu":"Mods","name":"Private title","commands":[{"id":"show","label":"Show","action":"render"}],"template":"Private content"}`
	for _, tc := range []struct {
		src   string
		valid bool
	}{{valid, true}, {valid + "trailing", false}} {
		if err := os.WriteFile("candidate.json", []byte(tc.src), 0600); err != nil {
			t.Fatal(err)
		}
		out.Reset()
		err := app.run([]string{"mod", "check", "candidate.json", "--json"})
		var result struct {
			Valid bool `json:"valid"`
		}
		if (err == nil) != tc.valid || json.Unmarshal(out.Bytes(), &result) != nil || result.Valid != tc.valid || strings.Contains(out.String(), "Private") {
			t.Errorf("validation: %v %s", err, out)
		}
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("HOME"), ".config", "ferro-tui")); !os.IsNotExist(err) {
		t.Fatal("unexpected config write")
	}
}

func TestModDirectoryStillLaunches(t *testing.T) {
	app, _ := testCLI(t)
	t.Chdir(t.TempDir())
	if err := os.Mkdir("mod", 0700); err != nil {
		t.Fatal(err)
	}
	opened := false
	app.open = func(dir, config, bin string, extra []runner.Command) error {
		opened = filepath.Base(dir) == "mod"
		return nil
	}
	if err := app.run([]string{"mod"}); err != nil || !opened {
		t.Fatal("directory name reserved", err)
	}
}

func TestPackCapabilitiesMentionedInUsage(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "mod pack-capabilities [--json]") {
		t.Error("missing pack help", err)
	}
	if err := app.modCommand(nil); err == nil || !strings.Contains(err.Error(), "mod pack-capabilities") {
		t.Fatal("missing pack command in usage")
	}
}

func TestModDiscoveryDescriptions(t *testing.T) {
	for command, description := range map[string]string{"pane-capabilities": "List panes and supported Mod schemas", "pack-capabilities": "List dashboard pack formats and limits"} {
		_, rest, ok := strings.Cut(help, "mod "+command+" [--json]\n")
		line, _, _ := strings.Cut(rest, "\n")
		if !ok || strings.TrimSpace(line) != description {
			t.Errorf("wrong description for %s: %s", command, line)
		}
	}
}

func TestPackCheckArguments(t *testing.T) {
	app, out := testCLI(t)
	if !strings.Contains(help, "mod check-pack FILE [--json]") {
		t.Error("missing pack check in help")
	}
	for _, args := range [][]string{{"check-pack"}, {"check-pack", "--json"}, {"check-pack", "--bad"}, {"check-pack", ""}, {"check-pack", "x", "y"}} {
		if err := app.modCommand(args); err == nil || !strings.Contains(err.Error(), "check-pack FILE") || out.Len() != 0 {
			t.Fatal("invalid usage", args, err)
		}
	}
}
