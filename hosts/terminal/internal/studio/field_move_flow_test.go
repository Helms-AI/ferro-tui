package studio

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestFieldMoveFromChat(t *testing.T) {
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
	const answer = "private reviewer"
	keyboard(w, tcell.KeyDown)
	typeText(w, answer)
	keyboard(w, tcell.KeyTab)

	check := func(order ...string) {
		t.Helper()
		form := b.preview.entry
		if len(form.Fields) != len(order) {
			t.Fatal("field count changed", w.notice)
		}
		values := b.preview.form.values()
		result, err := form.PreviewTemplate(values)
		if err != nil {
			t.Fatal(err)
		}
		paragraphs := strings.Split(result.Template, "\n\n")
		if len(paragraphs) != len(order)+1 {
			t.Fatal("expected heading and three field paragraphs")
		}
		for i, label := range order {
			if form.Fields[i].Label != label || !strings.Contains(paragraphs[i+1], label) {
				t.Fatalf("expected %s at position %d in form and brief, got %s: %s", label, i, form.Fields[i].Label, w.notice)
			}
			if label == "Owner" && (form.Fields[i].ID != id || b.preview.form.chosen != i || values[id] != answer || !strings.Contains(paragraphs[i+1], answer)) {
				t.Fatal("selection and private answer must follow Owner", w.notice)
			}
		}
		raw, err := json.Marshal(form.Manifest)
		if err != nil || strings.Contains(string(raw), answer) || strings.Contains(string(raw), w.attachment) {
			t.Fatal("private data entered workflow definition", err)
		}
		if w.attachment != "private notes" || b.instruction.text() != "" || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || len(w.mods.entries) != 0 {
			t.Fatal("unexpected remote work, registration or Chat change", w.notice)
		}
	}

	check("Branch", "Owner", "Risks")
	typeText(w, "Move this field first")
	keyboard(w, tcell.KeyEnter)
	check("Owner", "Branch", "Risks")
	keyboard(w, tcell.KeyCtrlZ)
	check("Branch", "Owner", "Risks")
	keyboard(w, tcell.KeyCtrlY)
	check("Owner", "Branch", "Risks")
	typeText(w, "Move field Owner last")
	keyboard(w, tcell.KeyEnter)
	check("Branch", "Risks", "Owner")
}
