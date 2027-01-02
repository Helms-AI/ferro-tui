package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardResumeInstruction(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.previewNamedDashboard("Mod health")
	b := &w.mods.builder
	keyboard(w, tcell.KeyTab)
	typeText(w, "Ad Mods")
	keyboard(w, tcell.KeyHome)
	keyboard(w, tcell.KeyRight)
	keyboard(w, tcell.KeyRight)
	keyboard(w, tcell.KeyTab)
	if !b.focus {
		t.Fatal("expected preview")
	}
	w.key(tcell.NewEventKey(tcell.KeyRune, 'k', tcell.ModAlt))
	if !b.focus || b.instruction.text() != "Ad Mods" {
		t.Fatal("modified key became input")
	}
	typeText(w, "d paused")
	if b.focus || b.instruction.text() != "Add paused Mods" || b.instruction.pos != 10 || b.history.Revision() != 1 {
		t.Fatal("lost caret", b.instruction.text(), b.instruction.pos)
	}
}
