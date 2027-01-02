package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFormExitKeepsHiddenRedoAnswer(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Greeting", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	typeText(w, "Edit my saved form Greeting")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.original == nil || b.original.ID != e.ID {
		t.Fatal(w.notice)
	}
	typeText(w, "Add a text field called Owner")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyDown)
	typeText(w, "private sample")
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyCtrlZ)
	if _, ok := b.preview.form.fields["owner"]; ok {
		t.Fatal("field still present")
	}
	keyboard(w, tcell.KeyEscape)
	if b.stage != builderDiscard {
		t.Fatal("lost hidden answer on exit")
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlY)
	if b.preview.form.values()["owner"] != "private sample" || !e.Current() {
		t.Fatal("redo did not restore sample")
	}
}
