package studio

import (
	"regexp"
	"strings"
)

var workflowPhrase = regexp.MustCompile(`(?i)^(?:please +)?(?:turn this (?:chat|conversation) into a (?:reusable )?workflow|(?:build|create) a (?:reusable )?workflow from this (?:chat|conversation))[.!]?$`)

func workflowRequest(text string) bool {
	return workflowPhrase.MatchString(strings.TrimSpace(text))
}

// Saved conversations restore adjacent prompts and replies without reports.
// Live reports distinguish completed primary replies from side conversations.
func workflowSources(history []turn) []string {
	var prompts []string
	seen := make(map[string]bool)
	for i := len(history) - 1; i > 0; i-- {
		q, a := &history[i-1], &history[i]
		if !completedExchange(q, a) || seen[q.body] {
			continue
		}
		seen[q.body] = true
		prompts = append(prompts, q.body)
	}
	return prompts
}

func completedExchange(q, a *turn) bool {
	if q.who != "You" || q.incomplete || a.incomplete || a.who == "You" || strings.TrimSpace(a.who) == "" {
		return false
	}
	if r := a.report; r != nil && (r.side || r.state != requestComplete) {
		return false
	}
	return strings.TrimSpace(q.body) != "" && strings.TrimSpace(a.body) != ""
}
