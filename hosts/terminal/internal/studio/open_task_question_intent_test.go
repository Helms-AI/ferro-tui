package studio

import (
	"slices"
	"strings"
	"testing"
)

func TestParseOpenTaskQuestion(t *testing.T) {
	for _, tc := range []struct {
		text            string
		names           []string
		board, question string
	}{
		{"Ask agents about open tasks on Project board: Which should we tackle first?", nil, "Project board", "Which should we tackle first?"},
		{"Ask Codex and Claude Code about open tasks on team-board: Prioritize", []string{"Codex", "Claude Code"}, "team-board", "Prioritize"},
		{"Please, ask cOdEx, Ollama ABOUT OPEN TASKS ON \"CI and QA: on call\": Notes:\n  Review\n\nAsk agents about open tasks on B: Why?", []string{"cOdEx", "Ollama"}, "CI and QA: on call", "Notes:\n  Review\n\nAsk agents about open tasks on B: Why?"},
	} {
		names, board, question, _, matched, err := parseScopedTaskQuestion(tc.text)
		if !matched || err != nil || !slices.Equal(names, tc.names) || (tc.names == nil && names != nil) || board != tc.board || question != tc.question {
			t.Errorf("%q returned %v %q %q %v %v", tc.text, names, board, question, matched, err)
		}
	}
}

func TestParseOpenTaskQuestionCorrection(t *testing.T) {
	for _, text := range []string{
		"Ask agents about open tasks on Private", "Ask agents about open tasks on Private: ", "Ask agents about open tasks: What?",
		"Ask Codex about open tasks on: Private", "Ask agents about open tasks on Private on Another: What?",
		"Ask Missing and Codex about open tasks on Private: What?", "Ask Claude and Claude Code about open tasks on Private: What?",
		"Ask agents about open tasks on Private then publish: What?", "Ask agents about open tasks on Private\nmore: What?",
		"Ask agents about open tasks on \"Private: What?", "Ask agents about open tasks on ../Private: What?",
		"Ask agents about open tasks on " + strings.Repeat("x", 81) + ": What?",
	} {
		names, board, question, _, matched, err := parseScopedTaskQuestion(text)
		if !matched || err == nil || names != nil || board != "" || question != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe correction for %.70q", text)
		}
	}
}

func TestParseOpenTaskQuestionLeavesChatAlone(t *testing.T) {
	for _, text := range []string{
		"Ask agents: Tell me about open tasks on Project board: What?", "Ask Codex: Hi\nAsk agents about open tasks on Project board: Explain",
		"Ask agents using workflow Review: Ask about open tasks on Daily", "Explain Ask agents about open tasks on Daily: What?",
		"Ask agents about task \"Notes about open tasks\" on Daily: Explain",
		"Ask agents about task Review on Daily: Explain", "Show tasks on Project board", "Ask agents about open tickets",
	} {
		names, board, question, _, matched, err := parseScopedTaskQuestion(text)
		if matched || err != nil || names != nil || board != "" || question != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
