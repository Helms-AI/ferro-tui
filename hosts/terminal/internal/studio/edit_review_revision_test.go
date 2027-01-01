package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestReviewQuestionDuringRefinement(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	m, err := mod.TextWorkflow("Daily", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	next := m
	next.Title = "Weekly"
	m.ReviewQuestion = "Private question?"
	if !w.previewFormTemplate(m) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	prompt, err := draftPrompt("Rename this", &m)
	if err != nil || strings.Contains(prompt, m.ReviewQuestion) {
		t.Fatal("shared local question", err)
	}
	b.stage, b.base = builderWaiting, b.history.Revision()
	b.request = agent.Request{Provider: w.provider(), Effort: w.prefs.requestEffort("codex"), Model: w.prefs.Models["codex"], Prompt: prompt}
	w.receiveBuilder(designReply{proposal: next})
	if got, ok := b.history.Current(); !ok || got.Title != "Weekly" || got.ReviewQuestion != m.ReviewQuestion {
		t.Error("unrelated refinement lost local question", w.notice)
	}
	for _, summary := range []string{designSummary(m, next), designSummary(next, m)} {
		if !strings.Contains(summary, "Review question") || strings.Contains(summary, m.ReviewQuestion) {
			t.Error("missing private-safe change summary", summary)
		}
	}
}
