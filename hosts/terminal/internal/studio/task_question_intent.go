package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	taskQuestionMarker    = regexp.MustCompile(`(?i)\s+about\s+task\b`)
	taskQuestionTarget    = regexp.MustCompile(`^ +` + sectionTitlePattern + ` +(?i:on) +` + sectionTitlePattern + ` *:`)
	taskQuestionDelimiter = regexp.MustCompile(`(?i)(?:^| )(?:on|about +task|using +workflow|about +` + taskScopePattern + ` +tasks)(?: |$)`)
	errTaskQuestion       = errors.New("Try “Ask agents about task Review API on Project board: What should we test?”")
)

func parseTaskQuestion(text string) (names []string, board, title, question string, matched bool, err error) {
	text = strings.TrimSpace(text)
	header, _, _ := strings.Cut(text, ":")
	if !sourceQuestionStart.MatchString(header) {
		return nil, "", "", "", false, nil
	}
	marker := taskQuestionMarker.FindStringIndex(header)
	if marker == nil || scopedTaskQuestionMarker.MatchString(header[:marker[0]]) || workflowQuestionMarker.MatchString(header[:marker[0]]) {
		return nil, "", "", "", false, nil
	}
	// A quoted task can contain a colon. Only the delimiter after the board
	// starts the question, which is passed unchanged to the recipient parser.
	target := taskQuestionTarget.FindStringSubmatch(text[marker[1]:])
	if target == nil {
		return nil, "", "", "", true, errTaskQuestion
	}
	end := marker[1] + len(target[0])
	title, titleOK := taskQuestionName(target[1])
	board, boardOK := taskQuestionName(target[2])
	if !titleOK || !boardOK || clean(text[:end]) != text[:end] {
		return nil, "", "", "", true, errTaskQuestion
	}
	names, question, matched, err = parseAgentQuestion(text[:marker[0]] + text[end-1:])
	if !matched || err != nil {
		return nil, "", "", "", true, errTaskQuestion
	}
	return names, board, title, question, true, nil
}

func taskQuestionName(raw string) (string, bool) {
	if !strings.HasPrefix(raw, `"`) && taskQuestionDelimiter.MatchString(raw) {
		return "", false
	}
	return sectionTitle(raw)
}
