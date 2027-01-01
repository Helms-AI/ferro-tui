package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestRenameTabInChat(t *testing.T) {
	m, err := mod.DashboardComponentExample("tabs")
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "team", "Team"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Edit dashboard Team: Rename tab Checks to CI")
	w.submit()
	b := &w.mods.builder
	if b.history.Revision() != 2 {
		t.Fatal(w.notice, b.turns)
	}
	screen := composerScreen(t, 144, 30)
	check := func(title string) {
		t.Helper()
		tab := b.preview.entry.View[0].Children[1]
		if tab.Label != title || tab.Shortcut != "c" || len(b.preview.dashboard.cells) != 0 || !e.Current() || w.busy != "" || w.confirm != nil || b.request.Prompt != "" {
			t.Fatal("unexpected revision", w.notice, b.turns)
		}
		w.paint(screen)
		if b.preview.dashboard.tabs["/0"] != 1 || !strings.Contains(screenText(screen), "[c] "+title) {
			t.Fatal("lost selection", title, b.preview.dashboard.tabs)
		}
	}
	check("CI")
	keyboard(w, tcell.KeyCtrlZ)
	check("Checks")
	keyboard(w, tcell.KeyCtrlY)
	check("CI")
	typeText(w, "Rename this tab to Gate")
	keyboard(w, tcell.KeyEnter)
	check("Gate")
}
