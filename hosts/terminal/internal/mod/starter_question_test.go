package mod

import (
	"strings"
	"testing"
)

func TestStarterReviewQuestions(t *testing.T) {
	questions := map[string]string{
		"pull-request-review": "What regressions and missing tests does this brief suggest? Distinguish evidence from assumptions and flag missing context.",
		"mission-planning":    "Which dependencies, verification gaps or unclear stop conditions could block this mission? Suggest concrete checks.",
	}
	for _, starter := range WorkflowStarters().Starters {
		t.Run(starter.ID, func(t *testing.T) {
			m, err := StarterDraft(starter.Title, "My workflow")
			if err != nil {
				t.Fatal(err)
			}
			want := questions[starter.ID]
			if m.ReviewQuestion != want {
				t.Errorf("review question = %q, want %q", m.ReviewQuestion, want)
			}
			design, err := EncodeFormDesign(m)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(design, "review_question") || want != "" && strings.Contains(design, want) {
				t.Fatal("local review question leaked into portable design")
			}
			decoded, err := DecodeFormDesign(design)
			if err != nil || decoded.ReviewQuestion != "" || decoded.Template != m.Template {
				t.Fatal("unexpected portable design", err)
			}
		})
	}
}
