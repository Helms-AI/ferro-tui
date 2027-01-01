package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRemoveSectionAfterOtherEdits(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.previewNamedDashboard("Mod health")
	b := &w.mods.builder
	first := len(b.preview.entry.View)
	edit := func(text string) { typeText(w, text); keyboard(w, tcell.KeyEnter) }
	edit("Add Project Pulse as a section")
	edit("Add the file count")
	if b.history.Revision() != 3 || len(b.preview.entry.Commands) != 1 || b.preview.entry.Commands[0].Action != "test" {
		t.Fatal("setup", w.notice)
	}
	edit("Remove section Project Pulse")
	view := b.preview.entry.View
	if b.history.Revision() != 4 || len(view) != first+1 || view[first].Binding != "workspace.files" || len(b.preview.entry.Commands) != 1 || b.preview.entry.Commands[0].Action != "render" || w.confirm != nil || b.request.Prompt != "" || w.busy != "" {
		t.Fatal("section was not removed independently", w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if len(b.preview.entry.Commands) != 1 || b.preview.entry.Commands[0].Action != "test" {
		t.Fatal("undo lost the button")
	}
	keyboard(w, tcell.KeyCtrlY)
	edit("Remove section Project Pulse")
	if w.notice == "" || b.instruction.text() != "Remove section Project Pulse" || b.history.Revision() != 6 || b.request.Prompt != "" {
		t.Fatal("missing local correction", w.notice)
	}
}
