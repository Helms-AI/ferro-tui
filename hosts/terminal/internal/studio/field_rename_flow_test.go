package studio

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFieldRenameFromChat(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private notes"
	w.draft.set("Build a workflow called Release check with fields Branch, Owner and Risks")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || !b.focus || len(b.preview.entry.Fields) != 3 || b.preview.entry.Fields[1].Label != "Owner" {
		t.Fatal("expected Release check form preview", w.menu, w.notice)
	}
	id := b.preview.entry.Fields[1].ID
	original := b.preview.entry.Template
	const answer = "private reviewer"
	keyboard(w, tcell.KeyDown)
	typeText(w, answer)
	keyboard(w, tcell.KeyTab)
	check := func(label string) {
		t.Helper()
		form := b.preview.entry
		if len(form.Fields) != 3 || form.Fields[1].ID != id || form.Fields[1].Label != label || form.Template != strings.Replace(original, "Owner", label, 1) {
			t.Fatal("expected stable field ID and matching generated label", label, w.notice)
		}
		values := b.preview.form.values()
		result, err := form.PreviewTemplate(values)
		if err != nil || values[id] != answer || !strings.Contains(result.Template, label) || !strings.Contains(result.Template, answer) {
			t.Fatal("private answer missing from rendered preview", err)
		}
		raw, err := json.Marshal(form.Manifest)
		if err != nil || strings.Contains(string(raw), answer) || strings.Contains(string(raw), w.attachment) {
			t.Fatal("private data entered workflow definition", err)
		}
		if w.attachment != "private notes" || b.instruction.text() != "" || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || len(w.mods.entries) != 0 {
			t.Fatal("unexpected remote work, registration or Chat change", w.notice)
		}
	}
	check("Owner")
	typeText(w, "Rename field Owner to Reviewer")
	keyboard(w, tcell.KeyEnter)
	check("Reviewer")
	keyboard(w, tcell.KeyCtrlZ)
	check("Owner")
	keyboard(w, tcell.KeyCtrlY)
	check("Reviewer")
}
