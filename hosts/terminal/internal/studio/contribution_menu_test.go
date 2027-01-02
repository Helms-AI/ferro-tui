package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestShowModsInMenu(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.attachment = "private notes"
	for _, text := range []string{"Show Mods in Tools", "Show Mods in Team then run tests"} {
		w.draft.set(text)
		keyboard(w, tcell.KeyEnter)
		if !w.localDashboardRequest(text) || w.menu != "" || w.notice == "" || w.draft.text() != text {
			t.Fatalf("missing local correction: %q", text)
		}
	}
	w.draft.set("Show Mods in team")
	keyboard(w, tcell.KeyEnter)
	if rows := w.options(); len(rows) != 1 || rows[0].label != "Quality" {
		t.Fatal("expected one Team contribution", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != modDetailMenu || w.selectedMod() == nil || w.selectedMod().Path != e.Path || w.attachment != "private notes" || w.active().Pane != "chat" || len(w.history) > 0 {
		t.Fatal("expected management only", w.menu, w.notice)
	}
}

func TestShowCustomMenuByExactLabel(t *testing.T) {
	w, _ := withMod(t, modWizard{name: "Daily", menu: "Design & QA"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Show Mods in Design & QA")
	keyboard(w, tcell.KeyEnter)
	if rows := w.options(); len(rows) != 1 || rows[0].label != "Daily" {
		t.Fatal("custom menu not found", w.notice)
	}
}
