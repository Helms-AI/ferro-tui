package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestReviewQuestionInNewWorkflow(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Create a workflow called Launch using template mission-planning")
	keyboard(w, tcell.KeyEnter)
	if w.mods.builder.focus {
		keyboard(w, tcell.KeyTab)
	}
	const question = "Which risks remain?"
	typeText(w, "Set the review question to "+question)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu || w.mods.wizard.manifest().ReviewQuestion != question {
		t.Fatal("new workflow lost question before approval")
	}
	s := composerScreen(t, 100, 36)
	w.paint(s)
	if !strings.Contains(screenText(s), question) {
		t.Fatal("missing review question in save summary")
	}
}
