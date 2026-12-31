package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func fixture(t *testing.T) *workspace {
	t.Helper()
	w := newWorkspace(t.TempDir(), t.TempDir(), "", defaults(), nil)
	w.menu = ""
	return w
}
func TestWorkspaceFileBoundaries(t *testing.T) {
	w := fixture(t)
	if err := os.WriteFile(filepath.Join(w.dir, "main.ferro"), []byte("source"), 0600); err != nil {
		t.Fatal(err)
	}
	os.Symlink("main.ferro", filepath.Join(w.dir, "escape.ferro"))
	w.refresh()
	if len(w.files) != 1 || w.source != "source" {
		t.Fatal(w.files, w.source)
	}
}
func TestAssistantProposals(t *testing.T) {
	w := fixture(t)
	w.answer("```ferro-ui\n{\"pane\":\"tools\"}\n```")
	if w.proposal.kind != "ferro-ui" || w.layout.Pane == "tools" {
		t.Fatal("must preview first")
	}
	w.accept()
	if w.layout.Pane != "tools" {
		t.Fatal("apply")
	}
	w.answer("```ferro-action\nprivate.example\n```")
	if w.proposal.kind != "" {
		t.Fatal("model accessed private tool")
	}
	w.answer("```ferro-action\ncheck\n```")
	if w.proposal.kind != "ferro-action" {
		t.Fatal("tool suggestion lost")
	}
	keyboard(w, tcell.KeyF6)
	typeText(w, "d")
	w.prefs.Mode = "Read only"
	w.answer("```diff\nmalformed\n```")
	if w.proposal.kind != "" {
		t.Fatal("read-only patch")
	}
}
func TestApproval(t *testing.T) {
	w := fixture(t)
	w.request(runner.Command{ID: "private.demo", Program: "/bin/echo", Risk: "private", Label: "Example"})
	if w.confirm == nil || w.busy != "" {
		t.Fatal("private tool ran without approval")
	}
	w.confirm = nil
	w.request(runner.Command{ID: "test", Program: "/bin/echo", Risk: "execute"})
	if w.confirm == nil {
		t.Fatal("tests execute untrusted code")
	}
}
func TestPromptPrivacy(t *testing.T) {
	w := fixture(t)
	w.output = "private material"
	w.commands = append(w.commands, runner.Command{ID: "private.name", Risk: "private"})
	got := w.prompt("explain")
	if strings.Contains(got, "private material") || strings.Contains(got, "private.name") || !strings.Contains(got, "ferro-ui") {
		t.Fatal(got)
	}
}
