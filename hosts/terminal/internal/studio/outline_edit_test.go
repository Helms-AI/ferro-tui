package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestOutlineStageRemoval(t *testing.T) {
	m, err := mod.Dashboard("Review", []mod.Component{{Kind: "metric", Binding: string(lastTest)}, {Kind: "button", Action: "test"}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Quality", "quality"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Explain dashboard Quality")
	w.submit()
	keyboard(w, tcell.KeyEnd)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "/ Remove") {
		t.Fatal(screenText(s))
	}
	w.draft.set("private")
	w.attachment = "private"
	typeText(w, "/")
	b := &w.mods.builder
	if w.menu != builderMenu || b.original == nil || b.original.ID != "quality" || b.history.Revision() != 1 || b.instruction.text() == "" || w.confirm != nil || w.busy != "" {
		t.Fatal(w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 2 || len(b.preview.entry.View) != 1 || b.preview.entry.View[0].Kind != "metric" || w.confirm != nil || w.draft.text() != "private" || w.attachment != "private" || !e.Current() {
		t.Fatal("expected local preview", w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if len(b.preview.entry.View) != 2 || !e.Current() {
		t.Fatal("undo failed")
	}
}
