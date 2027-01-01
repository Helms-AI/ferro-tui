package studio

import (
	"slices"
	"strings"
	"testing"
)

func TestParseTaskQuestion(t *testing.T) {
	for _, tc := range []struct {
		text                   string
		names                  []string
		board, title, question string
	}{
		{"Ask agents about task Review API on Project board: What should we test?", nil, "Project board", "Review API", "What should we test?"},
		{"Ask Codex and Claude Code about task Review API on Project board: Check this", []string{"Codex", "Claude Code"}, "Project board", "Review API", "Check this"},
		{"Please ask cOdEx, Ollama ABOUT TASK \"Plan: CI and QA on staging\" ON team-board: Notes:\n  Review\n\nAsk agents about task A on B: Why?", []string{"cOdEx", "Ollama"}, "team-board", "Plan: CI and QA on staging", "Notes:\n  Review\n\nAsk agents about task A on B: Why?"},
		{"Ask Claude about task Révision on Équipe QA: Explain", []string{"Claude"}, "Équipe QA", "Révision", "Explain"},
	} {
		names, board, title, question, matched, err := parseTaskQuestion(tc.text)
		if !matched || err != nil || !slices.Equal(names, tc.names) || (tc.names == nil && names != nil) || board != tc.board || title != tc.title || question != tc.question {
			t.Errorf("%q returned %v %q %q %q %v %v", tc.text, names, board, title, question, matched, err)
		}
	}
}

func TestParseTaskQuestionCorrection(t *testing.T) {
	for _, text := range []string{
		"Ask agents about task Review on Private", "Ask agents about task Review on Private: ", "Ask agents about task on Private: What?",
		"Ask Codex about task Review: Private", "Ask agents about task Review on: Private", "Ask agents about task Review on Private on Other: What?",
		"Ask Missing and Codex about task Review on Private: What?", "Ask Claude and Claude Code about task Review on Private: What?",
		"Ask agents about task Review and deploy on Private: What?", "Ask agents about task Review on Private then publish: What?",
		"Ask agents about task Review on Private\nmore: What?", "Ask agents about task \"Bad on Private: What?", "Ask agents about task Review on ../Private: What?",
		"Ask agents about task " + strings.Repeat("x", 81) + " on Private: What?", "Ask agents about task Review on " + strings.Repeat("x", 81) + ": What?",
	} {
		names, board, title, question, matched, err := parseTaskQuestion(text)
		if !matched || err == nil || names != nil || board != "" || title != "" || question != "" || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
}

func TestParseTaskQuestionLeavesBodyAlone(t *testing.T) {
	for _, text := range []string{
		"Ask agents: Tell me about task Review API on Project board: What?", "Ask Codex: Hi\nAsk agents about task Review API on Project board: Explain",
		"Ask agents using workflow Review: Ask about task Release on Daily", "Explain Ask agents about task Review on Daily: What?", "Ask agents about tasks",
	} {
		names, board, title, question, matched, err := parseTaskQuestion(text)
		if matched || err != nil || names != nil || board != "" || title != "" || question != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
