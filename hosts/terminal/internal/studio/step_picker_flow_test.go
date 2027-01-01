package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStepPickerFlow(t *testing.T) {
	source, err := mod.TextWorkflow("Team contacts", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	source.ID, source.Name = "release-contacts", "Desk"
	source.Fields[0].Default = "private default"
	source.Template = "Check with {owner}"
	w, saved := withMod(t, source, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.mods.forms[saved.ID].fields["owner"].set("private answer")
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	w.agents = nil
	w.attachment = "private attachment"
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
	check := func() {
		t.Helper()
		if b.preview.form.values()["objective"] != "Ship offline search" || w.mods.forms[saved.ID].values()["owner"] != "private answer" || w.attachment != "private attachment" {
			t.Fatal("lost typed answer or context")
		}
		if w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || len(w.mods.entries) != 1 || !saved.Current() {
			t.Fatal("unexpected dispatch or registration", w.notice)
		}
	}
	search := func(query, label string) {
		t.Helper()
		keyboard(w, tcell.KeyEnter)
		if w.menu != "Add workflow step" || w.query.text() != "" || b.history.Revision() != 1 {
			t.Fatal("expected searchable step picker", w.menu, w.notice)
		}
		typeText(w, query)
		if rows := w.options(); len(rows) != 1 || !strings.Contains(rows[0].label, label) {
			t.Fatal("expected one workflow matching", query, w.query.text())
		}
		check()
	}
	search("Pull request review", "Pull request review")
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu || b.focus || b.instruction.text() != ask || !reflect.DeepEqual(original, b.preview.entry.Manifest) {
		t.Fatal("cancel lost preview or instruction", w.menu, w.notice)
	}
	check()
	search(source.ID, source.Name)
	keyboard(w, tcell.KeyEnter)
	combined := b.preview.entry.Manifest
	if w.menu != builderMenu || b.history.Revision() != 2 || b.instruction.text() != "" || combined.Title != original.Title || len(combined.Fields) != 5 || combined.Fields[4].ID != "owner" || combined.Fields[4].Default != "" || b.preview.form.values()["owner"] != "" || combined.Template != original.Template+"\n\n## "+source.Title+"\n\n"+source.Template {
		t.Fatal("expected single appended saved step with empty owner", w.menu, w.notice)
	}
	check()
	keyboard(w, tcell.KeyCtrlZ)
	if !reflect.DeepEqual(original, b.preview.entry.Manifest) {
		t.Fatal("undo lost original preview")
	}
	check()
	keyboard(w, tcell.KeyCtrlY)
	if !reflect.DeepEqual(combined, b.preview.entry.Manifest) || b.preview.form.values()["owner"] != "" {
		t.Fatal("redo changed workflow or imported saved values")
	}
	check()
}
