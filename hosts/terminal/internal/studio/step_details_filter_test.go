package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowStepDetailsFilter(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.modChat("Create a workflow called Launch using template mission-planning")
	b := &w.mods.builder
	b.focus = false
	b.instruction.set("Add a workflow step")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "pull-request-review")
	keyboard(w, tcell.KeyTab)
	s := composerScreen(t, 48, 16)
	w.paint(s)
	if !strings.Contains(screenText(s), "PR or branch") || strings.Contains(screenText(s), "Subject") {
		t.Fatal("expected exact filtered fields", screenText(s))
	}
}
