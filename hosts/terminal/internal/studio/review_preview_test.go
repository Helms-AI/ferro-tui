package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewQuestionPreview(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.TextWorkflow("Daily", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	m.ReviewQuestion = "Check **risks** for π?"
	if !w.previewFormTemplate(m) {
		t.Fatal(w.notice)
	}
	s := composerScreen(t, 110, 35)
	check := func(want bool) {
		t.Helper()
		w.paint(s)
		text := screenText(s)
		if strings.Contains(text, m.ReviewQuestion) != want || strings.Contains(text, "Agent question") != want {
			t.Fatal("expected literal review question in current preview", text)
		}
		if strings.Contains(w.mods.builder.preview.form.result, "risks") {
			t.Fatal("question became part of rendered context")
		}
	}
	check(true)
	if w.mods.builder.focus {
		keyboard(w, tcell.KeyTab)
	}
	typeText(w, "Remove the review question")
	keyboard(w, tcell.KeyEnter)
	check(false)
	keyboard(w, tcell.KeyCtrlZ)
	check(true)
}
