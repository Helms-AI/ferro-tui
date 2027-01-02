package studio

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMissionWorkflowFromChat(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Create a mission planning workflow called Release plan"
	w.draft.set(request)
	w.attachment = "private release notes"
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || !b.focus || b.original != nil || b.history.Revision() != 1 || w.draft.text() != "" || !w.localDashboardRequest(request) {
		t.Fatal("expected a new local mission workflow draft", w.menu, w.notice)
	}
	form := b.preview.entry
	if form.Title != "Release plan" || form.SchemaVersion != 1 || len(form.Commands) != 1 || form.Commands[0].Action != "render" || len(form.Fields) != 4 {
		t.Fatal("expected four-field render-only Release plan")
	}
	answers := []string{"Ship offline search", "Desktop only", "Test without network", "Stop after review"}
	for i, id := range []string{"objective", "scope", "verification", "stop"} {
		if field := form.Fields[i]; field.ID != id || field.Kind != "text" {
			t.Fatalf("expected text field %q, got %+v", id, field)
		}
		if i > 0 {
			keyboard(w, tcell.KeyDown)
		}
		typeText(w, answers[i])
	}
	screen := composerScreen(t, 140, 42)
	w.paint(screen)
	result := b.preview.form.result
	for _, answer := range answers {
		if !strings.Contains(result, answer) {
			t.Errorf("missing %q in rendered brief", answer)
		}
	}
	if strings.Contains(result, w.attachment) {
		t.Fatal("private attachment entered the brief")
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.name != "Release plan" {
		t.Fatal("missing separate save review", w.menu, w.notice)
	}
	raw, err := json.Marshal(w.mods.wizard.design.proposal)
	if err != nil {
		t.Fatal(err)
	}
	for _, private := range append(answers, w.attachment) {
		if strings.Contains(string(raw), private) {
			t.Error("private preview data entered the proposed workflow")
		}
	}
	if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
		t.Fatal("workflow saved before review", err)
	}
	if w.attachment != "private release notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || w.parallel.busy() || len(w.history) != 0 || len(w.runs.latest) != 0 {
		t.Fatal("unexpected dispatch or Chat change", w.notice)
	}
}
