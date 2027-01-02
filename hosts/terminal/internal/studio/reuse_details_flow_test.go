package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReuseDetailsFlow(t *testing.T) {
	source, err := mod.TextWorkflow("Owners", []string{"Objective", "Owner"})
	if err != nil {
		t.Fatal(err)
	}
	source.ID, source.Name = "owners", "Owners"
	source.Fields[0].Default = "private objective"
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
	check := func() {
		t.Helper()
		if b.preview.form.values()["objective"] != "Ship offline search" || w.mods.forms[saved.ID].values()["owner"] != "private answer" {
			t.Fatal("lost live answer")
		}
		if w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || len(w.mods.entries) != 1 || !saved.Current() {
			t.Fatal("unexpected dispatch or source change", w.notice)
		}
	}
	s := composerScreen(t, 100, 36)
	details := func() {
		t.Helper()
		check()
		if w.menu != "Workflow step details" || b.history.Revision() != 1 || !reflect.DeepEqual(original, b.preview.entry.Manifest) || b.instruction.text() != ask {
			t.Fatal("expected unchanged details before explicit reuse", w.menu, w.notice)
		}
		w.paint(s)
		text := screenText(s)
		for _, hidden := range []string{"private", "Ship offline search", "{owner}", "{objective}"} {
			if strings.Contains(text, hidden) {
				t.Fatal("details exposed answers, defaults or template text")
			}
		}
		for _, cue := range []string{"Reuse", "Objective", "Ctrl+R"} {
			if !strings.Contains(text, cue) {
				t.Fatalf("missing %q in details\n%s", cue, text)
			}
		}
	}
	details()
	keyboard(w, tcell.KeyEnter)
	details()
	keyboard(w, tcell.KeyCtrlR)
	check()
	combined := b.preview.entry.Manifest
	if w.menu != builderMenu || b.history.Revision() != 2 || b.instruction.text() != "" || len(combined.Fields) != 5 || !reflect.DeepEqual(combined.Fields[:4], original.Fields) || combined.Fields[4].ID != "owner" || combined.Fields[4].Default != "" || b.preview.form.values()["owner"] != "" || combined.Template != original.Template+"\n\n## "+source.Title+"\n\n"+source.Template {
		t.Fatal("expected a shared Objective and an empty Owner", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	check()
	if !reflect.DeepEqual(original, b.preview.entry.Manifest) {
		t.Fatal("undo lost mission preview")
	}
	keyboard(w, tcell.KeyCtrlY)
	check()
	if !reflect.DeepEqual(combined, b.preview.entry.Manifest) || b.preview.form.values()["owner"] != "" {
		t.Fatal("redo changed the shared step or copied answers")
	}
}
