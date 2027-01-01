package studio

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestTextWorkflowFromChat(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Build a workflow called Release check with fields Branch, Owner and Risks"
	const attachment = "private release notes"
	w.attachment = attachment
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || w.draft.text() != "" || !w.localDashboardRequest(request) {
		t.Fatal("expected a new local workflow preview", w.menu, w.notice)
	}
	checkLocal := func() {
		t.Helper()
		form := b.preview.entry
		if form.Title != "Release check" || form.SchemaVersion != 1 || len(form.Commands) != 1 || form.Commands[0].Action != "render" {
			t.Fatal("expected render-only Release check")
		}
		raw, err := json.Marshal(form.Manifest)
		if err != nil || strings.Contains(string(raw), attachment) || w.attachment != attachment {
			t.Fatal("attachment included or lost", err)
		}
		if b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("unexpected provider or tool activity", w.notice)
		}
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
			t.Fatal("preview registered or wrote a Mod", err)
		}
	}
	checkLocal()
	original := b.preview.entry.Manifest
	if len(original.Fields) != 3 {
		t.Fatal("expected three fields", original.Fields)
	}
	values := make(map[string]string)
	for i, label := range []string{"Branch", "Owner", "Risks"} {
		field := original.Fields[i]
		if field.Label != label || field.Kind != "text" {
			t.Fatalf("expected text field %s at index %d", label, i)
		}
		values[field.ID] = "entered " + label
	}
	result, err := original.PreviewTemplate(values)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range values {
		if !strings.Contains(result.Template, value) {
			t.Errorf("missing rendered value %q", value)
		}
	}
	if b.focus {
		keyboard(w, tcell.KeyTab)
	}
	typeText(w, "Add a toggle called Reviewed")
	keyboard(w, tcell.KeyEnter)
	checkLocal()
	fields := b.preview.entry.Fields
	if len(fields) != 4 || fields[3].Label != "Reviewed" || fields[3].Kind != "toggle" {
		t.Fatal("missing local toggle edit", w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	checkLocal()
	if !reflect.DeepEqual(b.preview.entry.Manifest, original) {
		t.Fatal("one undo must restore the original workflow")
	}
}
