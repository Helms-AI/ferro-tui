package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	taskBrowserStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:show|list)\s+tasks\s+on(?:\s+dashboard(?:\s+|$)|\s+|$)`)
	taskBrowserBoard = regexp.MustCompile(`^` + sectionTitlePattern + `$`)
	errTaskBrowser   = errors.New("Try “Show tasks on Project board”")
)

func parseTaskBrowser(text string) (board string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := taskBrowserStart.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	target := taskBrowserBoard.FindStringSubmatch(text[len(prefix):])
	if target != nil && clean(text) == text {
		if board, ok := taskQuestionName(target[1]); ok {
			return board, true, nil
		}
	}
	return "", true, errTaskBrowser
}
