package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSelectedFieldsFlow(t *testing.T) {
	for _, tc := range []struct {
		instruction string
		indices     []int
	}{
		{"Add fields Notes and Status from workflow Status report", []int{2, 1}},
		{"Add field Status from workflow Status report", []int{1}},
	} {
		t.Run(tc.instruction, func(t *testing.T) {
			source := modWizard{name: "Status report", kind: 2, menu: "Operations"}.manifest()
			source.Fields[0].Default = "private subject"
			source.Fields[1].Default = "Blocked"
			source.Fields[2].Default = "private notes"
			w, saved := withMod(t, source, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.mods.forms[saved.ID].fields["status"].set("Ready")
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set("Build a workflow called Daily with fields Subject and Owner")
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || !b.focus || len(b.preview.entry.Fields) != 2 || b.preview.entry.Fields[0].ID != source.Fields[0].ID {
				t.Fatal("expected a local draft with a matching Subject field", w.notice)
			}
			original := b.preview.entry.Manifest
			typeText(w, "Existing answer")
			keyboard(w, tcell.KeyTab)
			typeText(w, tc.instruction)
			keyboard(w, tcell.KeyEnter)
			check := func() {
				t.Helper()
				form := b.preview.entry.Manifest
				if len(form.Fields) != 2+len(tc.indices) || b.instruction.text() != "" {
					t.Fatal("expected only selected fields appended despite unselected Subject collision", len(form.Fields), w.notice)
				}
				if !reflect.DeepEqual(form.Fields[:2], original.Fields) || !strings.HasPrefix(form.Template, original.Template) {
					t.Fatal("existing fields or output changed")
				}
				previous := -1
				for i, index := range tc.indices {
					expected := source.Fields[index]
					expected.Default = ""
					pos := strings.Index(form.Template, "{"+expected.ID+"}")
					if !reflect.DeepEqual(form.Fields[i+2], expected) || pos <= previous {
						t.Fatal("incorrect definition or output order for", expected.ID)
					}
					previous = pos
				}
				if len(tc.indices) == 1 && strings.Contains(form.Template, "{notes}") {
					t.Fatal("unselected Notes leaked into output")
				}
				values := b.preview.form.values()
				if values["subject"] != "Existing answer" || values["status"] != "In progress" || values["notes"] != "" {
					t.Fatal("existing answer lost or source values copied")
				}
				if !saved.Current() || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || w.busy != "" || len(w.runs.latest) != 0 {
					t.Fatal("unexpected write or dispatch")
				}
			}
			check()
			keyboard(w, tcell.KeyCtrlZ)
			if !reflect.DeepEqual(b.preview.entry.Manifest, original) || b.preview.form.values()["subject"] != "Existing answer" {
				t.Fatal("one undo must restore Daily and its answer")
			}
			keyboard(w, tcell.KeyCtrlY)
			check()
		})
	}
}
