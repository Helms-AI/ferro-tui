package studio

import (
	"errors"
	"regexp"
	"strings"
)

const dashboardBrowserTarget = `\s+on(?:\s+dashboard(?:\s+|$)|\s+|$)`

var (
	taskBrowserStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:show|list)\s+tasks` + dashboardBrowserTarget)
	browserBoardName = regexp.MustCompile(`^` + sectionTitlePattern + `$`)
	errTaskBrowser   = errors.New("Try “Show tasks on Project board”")
)

func parseTaskBrowser(text string) (board string, matched bool, err error) {
	return parseBoardBrowser(text, taskBrowserStart, errTaskBrowser)
}

func parseBoardBrowser(text string, start *regexp.Regexp, hint error) (board string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := start.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	target := browserBoardName.FindStringSubmatch(text[len(prefix):])
	if target != nil && clean(text) == text {
		if board, ok := taskQuestionName(target[1]); ok {
			return board, true, nil
		}
	}
	return "", true, hint
}
