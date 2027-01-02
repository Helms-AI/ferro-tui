package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskHandoffFieldHintScreen(t *testing.T) {
	board, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Review API", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	form, err := board.TaskHandoff(mod.TasksOpen)
	if err != nil {
		t.Fatal(err)
	}
	w, _ := templatePreviewFixture(t)
	if !w.previewFormTemplate(form) {
		t.Fatal(w.notice)
	}
	typeText(w, "Morgan")
	keyboard(w, tcell.KeyDown)
	typeText(w, "Review the patch")
	keyboard(w, tcell.KeyDown)
	typeText(w, "Missing tests")
	keyboard(w, tcell.KeyTab)
	screen := composerScreen(t, 130, 32)
	w.paint(screen)
	const suggestion = "Add a text field called Deadline"
	text := screenText(screen)
	if !strings.Contains(text, suggestion) || strings.Contains(text, "Add a text field called Owner") {
		t.Errorf("expected a new field suggestion for Task handoff, got\n%s", text)
	}
	typeText(w, suggestion)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	fields := b.preview.entry.Fields
	if b.history.Revision() != 2 || len(fields) != 4 || fields[3].Label != "Deadline" || fields[3].Kind != "text" || b.request.Prompt != "" || b.instruction.text() != "" || b.stage != builderChat {
		t.Fatal("suggested field was not added locally", w.notice)
	}
	answers := b.preview.form.values()
	if answers["owner"] != "Morgan" || answers["next_step"] != "Review the patch" || answers["risks"] != "Missing tests" || answers[fields[3].ID] != "" {
		t.Fatal("adding the suggested field changed preview answers", answers)
	}
}
