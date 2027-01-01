package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRenameSelectedFormField(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Build a workflow called Release with fields Branch and Owner")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	for _, cmd := range []string{"Rename field Owner to Branch", "Rename this field to", "Rename this field to Approver then send", "Rename field Unknown to Reviewer"} {
		b.instruction.set(cmd)
		keyboard(w, tcell.KeyEnter)
		if b.history.Revision() != 1 || b.stage != builderChat || w.notice == "" || b.instruction.text() != cmd {
			t.Fatal("lost local correction", cmd, w.notice)
		}
	}
	b.instruction.set("Rename this field to Review owner")
	keyboard(w, tcell.KeyEnter)
	m, ok := b.history.Current()
	if !ok || b.history.Revision() != 2 || m.Fields[1].Label != "Review owner" || m.Fields[1].ID != "owner" {
		t.Fatal("missed selected field", w.notice)
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyTab)
	b.instruction.set("Rename this field to Release owner")
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 2 || b.stage != builderChat || w.notice == "" {
		t.Fatal("command treated as selected field")
	}
}
