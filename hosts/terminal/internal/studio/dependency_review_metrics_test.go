package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyReviewNeedsMetricAfterEditing(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "metrics", Value: "dashboard:pulse"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, owner := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Create missing dashboard pulse for dashboard Desk")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Git dashboard")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu {
		t.Fatal(w.menu, w.notice)
	}
	edited, err := mod.Dashboard("Pretty title", []mod.Component{{Kind: "text", Value: "No measurements"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.history.Push(edited); err != nil {
		t.Fatal(err)
	}
	b.recordRevision(edited)
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != builderMenu || !strings.Contains(strings.ToLower(w.notice), "metric") || !owner.Current() {
		t.Fatal("missing projection was accepted", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.manifest().ID != "pulse" {
		t.Fatal("failed to recover with undo", w.menu, w.notice)
	}
}
