package studio

import (
	"slices"
	"strings"
	"testing"
)

func TestParseAgentQuestion(t *testing.T) {
	for _, tc := range []struct {
		text     string
		names    []string
		question string
	}{
		{"Ask agents: Review this", nil, "Review this"},
		{"Please ask Codex and Claude Code: What changed?", []string{"Codex", "Claude Code"}, "What changed?"},
		{"ASK cOdEx, CLAUDE, Ollama: First line:\n  - second\n\nThird", []string{"cOdEx", "CLAUDE", "Ollama"}, "First line:\n  - second\n\nThird"},
		{"Ask Codex, Claude Code and Ollama: Compare.", []string{"Codex", "Claude Code", "Ollama"}, "Compare."},
		{"Please ask Claude:hello", []string{"Claude"}, "hello"},
		{"Ask Ollama: Explain a:b", []string{"Ollama"}, "Explain a:b"},
	} {
		names, question, matched, err := parseAgentQuestion(tc.text)
		if !matched || err != nil || !slices.Equal(names, tc.names) || (tc.names == nil && names != nil) || question != tc.question {
			t.Errorf("%q got %q %q %t %v", tc.text, names, question, matched, err)
		}
	}
}

func TestParseAgentQuestionCorrection(t *testing.T) {
	for _, text := range []string{
		"Ask Private and Claude Code: Private", "Ask agents", "Ask Codex", "Ask agents:   ", "Ask Codex and Claude Code:", "Ask Codex and Private: Private",
		"Ask Claude Code, Private: Private", "Ask agents and Codex: Private", "Ask Claude and: Private", "Ask Ollama,,Codex: Private",
		"Ask Codex or Claude: Private", "Ask Codex\nand Claude: Private", "Ask Claude and Claude Code: Private", "Ask Codex, CODEX: Private",
	} {
		names, question, matched, err := parseAgentQuestion(text)
		if names != nil || question != "" || !matched || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing local correction for %q", text)
		}
	}
}

func TestParseAgentQuestionLeavesChatAlone(t *testing.T) {
	for _, text := range []string{
		"What are my agents doing?", "Please ask the team: Who is on call?", "Ask support: Help", "Ask CodexTools: Help",
		"Ask Codex to review this file", "Ask agents how priorities work", "Ask Claude Code about Go", "How do I ask agents: review?", "Explain Ask Codex and Claude Code: Review", "/ask agents: Review",
	} {
		names, question, matched, err := parseAgentQuestion(text)
		if names != nil || question != "" || matched || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
