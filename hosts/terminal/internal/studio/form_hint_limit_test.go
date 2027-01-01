package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowHintRespectsTemplateLimit(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.PromptWorkflow("Review")
	if err != nil {
		t.Fatal(err)
	}
	m.Template += strings.Repeat("a", mod.FormCapabilities().MaxTemplateBytes-len(m.Template))
	if !w.previewFormTemplate(m) {
		t.Fatal("expected a valid full template")
	}
	screen := composerScreen(t, 110, 26)
	w.paint(screen)
	if strings.Contains(screenText(screen), "Add a text field") {
		t.Fatal("offered impossible field edit")
	}
}

func TestFormCorrectionRespectsExistingFieldID(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.PromptWorkflow("Review")
	if err != nil {
		t.Fatal(err)
	}
	m.Fields[0].ID = "owner"
	m.Template = strings.Replace(m.Template, "{target}", "{owner}", 1)
	if !w.previewFormTemplate(m) {
		t.Fatal("expected valid form")
	}
	b := &w.mods.builder
	b.instruction.set("Add a text field")
	if !w.localBuilderAction() || !strings.Contains(w.notice, "called Deadline") || b.history.Revision() != 1 {
		t.Fatal(w.notice)
	}
}
