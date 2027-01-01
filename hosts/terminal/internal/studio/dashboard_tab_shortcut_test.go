package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestEditTabShortcutLocally(t *testing.T) {
	m, err := mod.DashboardComponentExample("tabs")
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "team", "Team"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Edit dashboard Team: Set shortcut t for tab Checks")
	w.submit()
	b := &w.mods.builder
	check := func(key string) {
		t.Helper()
		if b.preview.entry.View[0].Children[1].Shortcut != key || len(b.preview.dashboard.cells) != 0 || !e.Current() || w.busy != "" || w.confirm != nil || b.request.Prompt != "" {
			t.Fatal("shortcut not local", w.notice, b.turns)
		}
	}
	if b.history.Revision() != 2 {
		t.Fatal(w.notice, b.turns)
	}
	check("t")
	if !strings.Contains(b.turns[len(b.turns)-1].result, "Checks") {
		t.Fatal("missing summary")
	}
	keyboard(w, tcell.KeyCtrlZ)
	check("c")
	keyboard(w, tcell.KeyCtrlY)
	check("t")
	screen := composerScreen(t, 144, 30)
	w.paint(screen)
	typeText(w, "Clear shortcut for this tab")
	keyboard(w, tcell.KeyEnter)
	check("")
}
