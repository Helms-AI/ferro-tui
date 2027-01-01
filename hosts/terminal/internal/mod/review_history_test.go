package mod_test

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowReviewQuestionHistory(t *testing.T) {
	m := sample("brief")
	m.Fields[0].Default = "private answer"
	m.ReviewQuestion = "What is missing?"
	c, e := exportSource(t, m)
	update := func(question string) {
		t.Helper()
		m.ReviewQuestion = question
		write(t, e.Path, m)
		e = one(t, c)
	}
	check := func(want ...string) {
		t.Helper()
		versions, err := e.DesignHistory()
		if err != nil || len(versions) != len(want) || e.DesignCount() != len(want) {
			t.Fatalf("expected %d distinct prior questions, got %d: %v", len(want), len(versions), err)
		}
		for i, v := range versions {
			preview, err := e.DesignAt(v)
			if err != nil || preview.ReviewQuestion != want[i] || preview.Fields[0].Default != "" || preview.Template != m.Template {
				t.Fatal("history lost question or restored a private answer", i, err)
			}
			design, err := mod.EncodeFormDesign(preview)
			if err != nil || strings.Contains(design, "review_question") || want[i] != "" && strings.Contains(design, want[i]) || strings.Contains(design, "private answer") {
				t.Fatal("portable provider design contains local data", err)
			}
		}
	}
	update("")
	check("What is missing?")
	m.Fields[0].Default = "updated answer"
	update("")
	check("What is missing?")
	update("Which tests?")
	check("", "What is missing?")
	update("Which risks?")
	update("Which blockers?")
	check("Which risks?", "Which tests?", "")
	update("Which tests?")
	check("Which blockers?", "Which risks?", "")
}
