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

func TestOfflineStarterGuideCLI(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	guide, err := mod.StarterGuide()
	if err != nil || len(guide.Starters) == 0 {
		t.Fatal("expected bundled starter guide", err)
	}
	if err := app.run([]string{"mod", "starter-guide", "--json"}); err != nil {
		t.Fatal("missing starter guide JSON", err)
	}
	want, err := json.Marshal(guide)
	if err != nil || !bytes.Equal(bytes.TrimSpace(out.Bytes()), want) {
		t.Fatal("CLI guide differs from bundled catalog", err)
	}
	out.Reset()
	if err := app.run([]string{"mod", "starter-guide"}); err != nil {
		t.Fatal("missing starter guide", err)
	}
	summary := out.String()
	for _, entry := range guide.Starters {
		if !strings.Contains(summary, entry.ID) || !strings.Contains(summary, entry.Prompt) {
			t.Errorf("missing stable ID or prompt for %s", entry.ID)
		}
		draft, err := mod.BundledDraft(mod.StarterRequest{SchemaVersion: entry.SchemaVersion, Template: entry.ID})
		if err != nil {
			t.Fatal(err)
		}
		out.Reset()
		if err := app.run([]string{"mod", "starter-guide", entry.ID, "--json"}); err != nil {
			t.Fatalf("inspect %s: %v", entry.ID, err)
		}
		var compact bytes.Buffer
		if err := json.Compact(&compact, out.Bytes()); err != nil {
			t.Fatal(err)
		}
		expected, err := json.Marshal(draft)
		if err != nil || !bytes.Equal(compact.Bytes(), expected) {
			t.Fatalf("expected exact bundled manifest for %s", entry.ID)
		}
	}
	for _, dir := range []string{".", os.Getenv("HOME")} {
		if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
			t.Fatal("unexpected offline write", files, err)
		}
	}
}

func TestStarterGuideCLIUsage(t *testing.T) {
	app, out := testCLI(t)
	t.Chdir(t.TempDir())
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "ferro-tui mod starter-guide") {
		t.Error("missing starter guide help", err)
	}
	for _, tail := range [][]string{{"Git dashboard", "--json"}, {"Mission planning", "--json"}, {"git", "--json"}, {"GIT-DASHBOARD", "--json"}, {"./git-dashboard", "--json"}, {"private.json", "--json"}, {"--verbose"}, {"--json", "--json"}, {"git-dashboard", "greeting", "--json"}, {"--json", "git-dashboard"}} {
		out.Reset()
		args := append([]string{"mod", "starter-guide"}, tail...)
		if err := app.run(args); err == nil || out.Len() != 0 {
			t.Errorf("expected rejection without output for %q", tail)
		}
	}
	app.out = closedModOutput{}
	for _, args := range [][]string{{"mod", "starter-guide"}, {"mod", "starter-guide", "--json"}, {"mod", "starter-guide", "mission-planning", "--json"}} {
		if err := app.run(args); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("lost writer error for %q: %v", args, err)
		}
	}
}
