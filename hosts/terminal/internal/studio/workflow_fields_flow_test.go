package studio

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowFieldsFlow(t *testing.T) {
	source := modWizard{name: "Status report", kind: 2, menu: "Operations"}.manifest()
	source.Fields[0].ID = "topic"
	source.Fields[0].Default = "private default"
	source.Fields[1].Default = "Blocked"
	source.Template = "private instructions {topic} {status} {notes}"
	source.Commands[0].Label = "Private source action"
	w, saved := withMod(t, source, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.agents = nil
	w.prefs.Agent = "offline"
	w.mods.forms[saved.ID].fields["topic"].set("private answer")
	w.mods.forms[saved.ID].fields["status"].set("Ready")
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private attachment"
	w.draft.set("Build a workflow called Daily with fields Owner and Branch")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || !b.focus || len(b.preview.entry.Fields) != 2 {
		t.Fatal("expected a local Daily draft", w.notice)
	}
	original := b.preview.entry.Manifest
	typeText(w, "Morgan")
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add fields from workflow Status report")
	keyboard(w, tcell.KeyEnter)
	check := func() {
		t.Helper()
		form := b.preview.entry.Manifest
		if len(form.Fields) != 5 || b.instruction.text() != "" {
			t.Fatal("expected all workflow fields in a single local edit", len(form.Fields), w.notice)
		}
		if !reflect.DeepEqual(form.Fields[:2], original.Fields) || form.ID != original.ID || form.Name != original.Name || form.Menu != original.Menu || form.Title != original.Title || !reflect.DeepEqual(form.Commands, original.Commands) || !strings.HasPrefix(form.Template, original.Template) {
			t.Fatal("field copy replaced destination content or identity")
		}
		for i, field := range source.Fields {
			field.Default = ""
			if !reflect.DeepEqual(form.Fields[i+2], field) || !strings.Contains(form.Template, "{"+field.ID+"}") {
				t.Errorf("missing field or changed options for %s", field.ID)
			}
		}
		values := b.preview.form.values()
		if values["owner"] != "Morgan" || values["topic"] != "" || values["status"] != "In progress" || values["notes"] != "" {
			t.Fatal("lost existing answer or imported saved values")
		}
		raw, err := json.Marshal(form)
		if err != nil || strings.Contains(strings.ToLower(string(raw)), "private") || strings.Contains(string(raw), "Morgan") {
			t.Fatal("private content copied into draft", err)
		}
		if !saved.Current() || w.mods.forms[saved.ID].values()["topic"] != "private answer" || w.attachment != "private attachment" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || len(w.mods.entries) != 1 {
			t.Fatal("unexpected dispatch, write or lost context")
		}
	}
	check()
	keyboard(w, tcell.KeyCtrlZ)
	if !reflect.DeepEqual(b.preview.entry.Manifest, original) || b.preview.form.values()["owner"] != "Morgan" {
		t.Fatal("one undo must restore Daily and its answer")
	}
	keyboard(w, tcell.KeyCtrlY)
	check()
}
