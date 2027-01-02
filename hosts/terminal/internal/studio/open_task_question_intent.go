package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var (
	scopedTaskQuestionMarker = regexp.MustCompile(`(?i)\s+about\s+` + taskScopePattern + `\s+tasks\b`)
	scopedTaskQuestionTarget = regexp.MustCompile(`(?i)^ +on +` + sectionTitlePattern + ` *:`)
)

func parseScopedTaskQuestion(text string) (names []string, board, question string, scope mod.TaskScope, matched bool, err error) {
	text = strings.TrimSpace(text)
	header, _, _ := strings.Cut(text, ":")
	if !sourceQuestionStart.MatchString(header) {
		return nil, "", "", "", false, nil
	}
	marker := scopedTaskQuestionMarker.FindStringSubmatchIndex(header)
	if marker == nil || taskQuestionMarker.MatchString(header[:marker[0]]) || workflowQuestionMarker.MatchString(header[:marker[0]]) {
		return nil, "", "", "", false, nil
	}
	// A quoted board name may contain a colon. Only the one after the
	// complete name separates the recipient selector from the question.
	scope = taskScopeFor(header[marker[2]:marker[3]])
	hint := func() error {
		return errors.New("Try “Ask agents about " + strings.ToLower(string(scope)) + " on Project board: What stands out?”")
	}
	target := scopedTaskQuestionTarget.FindStringSubmatch(text[marker[1]:])
	if target == nil {
		return nil, "", "", "", true, hint()
	}
	end := marker[1] + len(target[0])
	board, ok := taskQuestionName(target[1])
	if !ok || clean(text[:end]) != text[:end] {
		return nil, "", "", "", true, hint()
	}
	names, question, matched, err = parseAgentQuestion(text[:marker[0]] + text[end-1:])
	if !matched || err != nil {
		return nil, "", "", "", true, hint()
	}
	return names, board, question, scope, true, nil
}
