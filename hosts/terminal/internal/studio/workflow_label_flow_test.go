package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowLabelFlow(t *testing.T) {
	source, err := mod.TextWorkflow("Owners", []string{"Objective", "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	source.ID, source.Name = "owners", "Owners"
	source.Fields[0].Default = "private objective"
	source.Fields[1].Label = "Objec\u200btive"
	source.Fields[1].Default = "private owner"
	source.Template = "Contact {owner} about {objective}"
	w, saved := withMod(t, source, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.mods.forms[saved.ID].fields["owner"].set("private answer")
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	w.agents = nil
	w.draft.set("Create a workflow called Release using template mission-planning")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "Release" {
		t.Fatal("expected named mission preview", w.notice)
	}
	original := b.preview.entry.Manifest
	if !b.focus {
		keyboard(w, tcell.KeyTab)
	}
	typeText(w, "Ship offline search")
	keyboard(w, tcell.KeyTab)
	const ask = "Add a workflow step"
	typeText(w, ask)
	keyboard(w, tcell.KeyEnter)
	typeText(w, source.Name)
	if rows := w.options(); w.menu != "Add workflow step" || len(rows) != 1 || rows[0].label != source.Name {
		t.Fatal("missing saved workflow", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyTab)
	s := composerScreen(t, 100, 36)
	check := func() {
		t.Helper()
		if w.menu != "Workflow step details" || b.history.Revision() != 1 || !reflect.DeepEqual(original, b.preview.entry.Manifest) || b.instruction.text() != ask {
			t.Fatal("ambiguous field labels must not edit the workflow or leave details", w.menu, w.notice)
		}
		if b.preview.form.values()["objective"] != "Ship offline search" || w.mods.forms[saved.ID].values()["owner"] != "private answer" {
			t.Fatal("lost live answer")
		}
		if w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || len(w.mods.entries) != 1 || !saved.Current() {
			t.Fatal("unexpected dispatch or source change")
		}
		w.paint(s)
		text := screenText(s)
		for _, hidden := range []string{"private", "Ship offline search", "{owner}", "{objective}"} {
			if strings.Contains(text, hidden) {
				t.Fatal("details exposed answers, defaults or template text")
			}
		}
		if strings.Contains(text, "Ctrl+R") || strings.Contains(text, "Reuse") || !strings.Contains(text, "Cannot add") {
			t.Error("details offered reuse for two visually identical Objective labels")
		}
	}
	check()
	keyboard(w, tcell.KeyCtrlR)
	check()
}
