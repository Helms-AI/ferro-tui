package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	openTaskQuestionMarker = regexp.MustCompile(`(?i)\s+about\s+open\s+tasks\b`)
	openTaskQuestionTarget = regexp.MustCompile(`(?i)^ +on +` + sectionTitlePattern + ` *:`)
	errOpenTaskQuestion    = errors.New("Try “Ask agents about open tasks on Project board: Which should we tackle first?”")
)

func parseOpenTaskQuestion(text string) (names []string, board, question string, matched bool, err error) {
	text = strings.TrimSpace(text)
	header, _, _ := strings.Cut(text, ":")
	if !agentQuestionStart.MatchString(header) {
		return nil, "", "", false, nil
	}
	marker := openTaskQuestionMarker.FindStringIndex(header)
	if marker == nil || taskQuestionMarker.MatchString(header[:marker[0]]) || workflowQuestionMarker.MatchString(header[:marker[0]]) {
		return nil, "", "", false, nil
	}
	// A quoted board name may contain a colon. Only the one after the
	// complete name separates the recipient selector from the question.
	target := openTaskQuestionTarget.FindStringSubmatch(text[marker[1]:])
	if target == nil {
		return nil, "", "", true, errOpenTaskQuestion
	}
	end := marker[1] + len(target[0])
	board, ok := taskQuestionName(target[1])
	if !ok || clean(text[:end]) != text[:end] {
		return nil, "", "", true, errOpenTaskQuestion
	}
	names, question, matched, err = parseAgentQuestion(text[:marker[0]] + text[end-1:])
	if !matched || err != nil {
		return nil, "", "", true, errOpenTaskQuestion
	}
	return names, board, question, true, nil
}
