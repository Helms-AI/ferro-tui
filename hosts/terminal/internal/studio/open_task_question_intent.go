package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var (
	scopedTaskQuestionMarker = regexp.MustCompile(`(?i)\s+about\s+(open|active|pending|completed)\s+tasks\b`)
	scopedTaskQuestionTarget = regexp.MustCompile(`(?i)^ +on +` + sectionTitlePattern + ` *:`)
	errScopedTaskQuestion    = errors.New("Try “Ask agents about open tasks on Project board: Which should we tackle first?”")
)

func parseScopedTaskQuestion(text string) (names []string, board, question string, scope mod.TaskScope, matched bool, err error) {
	text = strings.TrimSpace(text)
	header, _, _ := strings.Cut(text, ":")
	if !agentQuestionStart.MatchString(header) {
		return nil, "", "", "", false, nil
	}
	marker := scopedTaskQuestionMarker.FindStringSubmatchIndex(header)
	if marker == nil || taskQuestionMarker.MatchString(header[:marker[0]]) || workflowQuestionMarker.MatchString(header[:marker[0]]) {
		return nil, "", "", "", false, nil
	}
	// A quoted board name may contain a colon. Only the one after the
	// complete name separates the recipient selector from the question.
	target := scopedTaskQuestionTarget.FindStringSubmatch(text[marker[1]:])
	if target == nil {
		return nil, "", "", "", true, errScopedTaskQuestion
	}
	end := marker[1] + len(target[0])
	board, ok := taskQuestionName(target[1])
	if !ok || clean(text[:end]) != text[:end] {
		return nil, "", "", "", true, errScopedTaskQuestion
	}
	names, question, matched, err = parseAgentQuestion(text[:marker[0]] + text[end-1:])
	if !matched || err != nil {
		return nil, "", "", "", true, errScopedTaskQuestion
	}
	switch strings.ToLower(header[marker[2]:marker[3]]) {
	case "open":
		scope = mod.TasksOpen
	case "active":
		scope = mod.TasksActive
	case "completed":
		scope = mod.TasksCompleted
	case "pending":
		scope = mod.TasksPending
	default:
		return nil, "", "", "", true, errScopedTaskQuestion
	}
	return names, board, question, scope, true, nil
}
