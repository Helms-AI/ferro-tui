package studio

import (
	"github.com/gdamore/tcell/v2"
	"testing"
)

func TestTabRedoAcrossNestedHistory(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Build a Git dashboard")
	w.submit()
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add Agent monitor as a tab")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Rename tab Agent monitor to Activity")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.history.Revision() != 3 || b.preview.dashboard.tabs["/0"] != 1 {
		t.Fatal(w.notice, b.turns)
	}
	keyboard(w, tcell.KeyCtrlZ)
	keyboard(w, tcell.KeyCtrlZ)
	for _, want := range []string{"Agent monitor", "Activity"} {
		keyboard(w, tcell.KeyCtrlY)
		tabs := rootTabs(b.preview.entry.Manifest)
		if len(tabs) != 2 || tabs[1].Label != want || b.preview.dashboard.tabs["/0"] != 1 {
			t.Fatal("lost tab on redo", want, b.preview.dashboard.tabs)
		}
	}
}
