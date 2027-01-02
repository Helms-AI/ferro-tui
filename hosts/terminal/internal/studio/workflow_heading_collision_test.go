package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowHeadingOnNameCollision(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Build a workflow called Release check with fields Branch and Owner")
	keyboard(w, tcell.KeyEnter)
	w.mods.entries = append(w.mods.entries, mod.Entry{Manifest: mod.Manifest{ID: "release-check", Name: "Release check"}})
	keyboard(w, tcell.KeyCtrlS)
	m := w.mods.wizard.manifest()
	if w.menu != wizardMenu || m.Title != "Release check 2" || !strings.HasPrefix(m.Template, "## Release check 2\n") {
		t.Fatal("stale generated title", m.Title, m.Template)
	}
	original, _ := w.mods.builder.history.Current()
	if original.Title != "Release check" || !strings.HasPrefix(original.Template, "## Release check\n") {
		t.Fatal("save preview changed the draft")
	}
}
