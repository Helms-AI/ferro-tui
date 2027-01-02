package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	// Recognize malformed local requests before checking the exact selector.
	sourceQuestionStart    = regexp.MustCompile(`(?i)^(?:please,?\s+)?ask\s+`)
	agentQuestionStart     = regexp.MustCompile(`(?i)^(?:please,? +)?ask +`)
	agentSelectorStart     = regexp.MustCompile(`(?i)^(?:agents|codex|claude(?: +code)?|ollama)\b`)
	agentSelectorTail      = regexp.MustCompile(`(?i)^\s*(?:$|[,;+/&]|(?:and|or)\b)`)
	agentSelectorSeparator = regexp.MustCompile(`(?i) *, *(?:and +)?| +and +`)
)

// Only parse the selector. Colons, newlines and indentation in the question
// belong to the user, and a bad recipient must never yield a partial list.
func parseAgentQuestion(text string) (names []string, question string, matched bool, err error) {
	text = strings.TrimSpace(text)
	start := agentQuestionStart.FindString(text)
	if start == "" {
		return nil, "", false, nil
	}
	selector, body, hasColon := strings.Cut(text[len(start):], ":")
	selector = strings.TrimSpace(selector)
	hint := errors.New("Try “Ask agents: Review this” or “Ask Codex and Claude Code: Review this”")
	first := agentSelectorStart.FindString(selector)
	if first == "" {
		if hasColon {
			for _, name := range agentSelectorSeparator.Split(selector, -1) {
				if questionAgentID(name) != "" {
					return nil, "", true, hint
				}
			}
		}
		return nil, "", false, nil
	}
	if !hasColon && !agentSelectorTail.MatchString(selector[len(first):]) {
		return nil, "", false, nil
	}
	question = strings.TrimSpace(body)
	if question == "" || clean(selector) != selector {
		return nil, "", true, hint
	}
	if strings.EqualFold(selector, "agents") {
		return nil, question, true, nil
	}
	seen := make(map[string]bool)
	for _, name := range agentSelectorSeparator.Split(selector, -1) {
		key := questionAgentID(name)
		if key == "" {
			return nil, "", true, hint
		}
		if seen[key] {
			return nil, "", true, hint
		}
		seen[key] = true
		names = append(names, name)
	}
	return names, question, true, nil
}

func questionAgentID(name string) string {
	key := strings.ToLower(name)
	switch key {
	case "claude code":
		return "claude"
	case "claude", "codex", "ollama":
		return key
	}
	return ""
}
