package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowDesignDisclosure(t *testing.T) {
	board, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Review API", Status: "In progress"}, {Title: "Private backlog", Status: "Done"}})
	if err != nil {
		t.Fatal(err)
	}
	form, err := board.TaskHandoff(mod.TasksOpen)
	if err != nil {
		t.Fatal(err)
	}
	const instruction = "Rename the first field"
	expected, err := draftPrompt(instruction, &form)
	if err != nil {
		t.Fatal(err)
	}
	w, _ := templatePreviewFixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	if !w.previewFormTemplate(form) {
		t.Fatal(w.notice)
	}
	typeText(w, "Private owner")
	keyboard(w, tcell.KeyDown)
	typeText(w, "Private plan")
	keyboard(w, tcell.KeyDown)
	typeText(w, "Private risk")
	keyboard(w, tcell.KeyTab)
	typeText(w, instruction)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.stage != builderReview || b.replies != nil || b.preview.form.values()["owner"] != "Private owner" {
		t.Fatal("expected review before sending with answers retained locally", w.notice)
	}
	screen := composerScreen(t, 110, 28)
	w.paint(screen)
	prompt := b.request.Prompt
	if prompt != expected || !strings.Contains(prompt, "Review API") || !strings.Contains(prompt, "In progress") || strings.Contains(prompt, "Private") {
		t.Fatal("provider prompt must contain only the original form design and revision request")
	}
	text := strings.ToLower(screenText(screen))
	if strings.Contains(text, "private owner") || strings.Contains(text, "private plan") || strings.Contains(text, "private risk") {
		t.Fatal("review exposed temporary answers")
	}
	for _, phrase := range []string{"send to codex", "template text", "task titles", "statuses", "no preview answers"} {
		if !strings.Contains(text, phrase) {
			t.Errorf("provider review missing %q", phrase)
		}
	}
}
