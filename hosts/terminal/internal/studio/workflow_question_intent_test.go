package studio

import (
	"slices"
	"strings"
	"testing"
)

func TestParseWorkflowQuestion(t *testing.T) {
	for _, tc := range []struct {
		text               string
		names              []string
		workflow, question string
	}{
		{"Ask agents using workflow Release gate: What is missing?", nil, "Release gate", "What is missing?"},
		{"Ask Codex and Claude Code using workflow Release gate: Review this", []string{"Codex", "Claude Code"}, "Release gate", "Review this"},
		{"Please ask cOdEx, Ollama USING WORKFLOW qa-gate: Notes:\n  Check this\n\nNext", []string{"cOdEx", "Ollama"}, "qa-gate", "Notes:\n  Check this\n\nNext"},
		{"Ask Claude using workflow Équipe  QA: Explain using workflow Other: what changed?", []string{"Claude"}, "Équipe  QA", "Explain using workflow Other: what changed?"},
	} {
		names, workflow, question, matched, err := parseWorkflowQuestion(tc.text)
		if !matched || err != nil || !slices.Equal(names, tc.names) || (tc.names == nil && names != nil) || workflow != tc.workflow || question != tc.question {
			t.Errorf("%q got %q %q %q %v %v", tc.text, names, workflow, question, matched, err)
		}
	}
}

func TestParseWorkflowQuestionCorrection(t *testing.T) {
	for _, text := range []string{
		"Ask agents using workflow Private", "Ask agents using workflow Private:  ", "Ask Codex using workflow: Private",
		"Ask Codex and Missing using workflow Private: Private", "Ask Missing and Claude Code using workflow Private: Private",
		"Ask Missing using workflow Private: Private", "Ask Claude and Claude Code using workflow Private: Private",
		"Ask agents using workflow Private then run: Private", "Ask agents using workflow Private using workflow Other: Private",
		"Ask agents using workflow ../Private: Private", "Ask agents using workflow Private\nmore: Private", "Ask agents using workflow " + strings.Repeat("x", 81) + ": Private",
	} {
		names, workflow, question, matched, err := parseWorkflowQuestion(text)
		if !matched || err == nil || names != nil || workflow != "" || question != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing safe correction for %.70q", text)
		}
	}
}

func TestParseWorkflowQuestionLeavesBodyAlone(t *testing.T) {
	for _, text := range []string{
		"Ask agents: using workflow Private: review this", "Ask Codex: What changed using workflow Release gate?",
		"Ask Codex and Claude Code: Explain this\nAsk agents using workflow Daily: review", "Ask agents: Hello",
		"Ask agents how to use a workflow", "What is wrong with using workflow Daily: deploy?", "Explain Ask agents using workflow Daily: review",
	} {
		names, workflow, question, matched, err := parseWorkflowQuestion(text)
		if matched || err != nil || names != nil || workflow != "" || question != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
