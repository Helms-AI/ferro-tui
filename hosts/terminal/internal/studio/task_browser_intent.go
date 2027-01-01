package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

const taskScopePattern = `(open|active|pending|completed)`

const dashboardBrowserTarget = `\s+on(?:\s+dashboard(?:\s+|$)|\s+|$)`

var (
	taskBrowserStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:show|list)\s+(?:` + taskScopePattern + `\s+)?tasks` + dashboardBrowserTarget)
	browserBoardName = regexp.MustCompile(`^` + sectionTitlePattern + `$`)
	errTaskBrowser   = errors.New("Try “Show tasks on Project board”")
)

func parseTaskBrowser(text string) (board string, matched bool, err error) {
	board, _, matched, err = parseTaskView(text)
	return board, matched, err
}

func parseTaskView(text string) (board string, scope mod.TaskScope, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := taskBrowserStart.FindStringSubmatch(text)
	if prefix == nil {
		return "", "", false, nil
	}
	board, err = boardBrowserTarget(text, prefix[0], errTaskBrowser)
	if err != nil {
		return "", "", true, err
	}
	return board, taskScopeFor(prefix[1]), true, nil
}

func taskScopeFor(word string) mod.TaskScope {
	switch strings.ToLower(word) {
	case "open":
		return mod.TasksOpen
	case "active":
		return mod.TasksActive
	case "pending":
		return mod.TasksPending
	case "completed":
		return mod.TasksCompleted
	default:
		return ""
	}
}

func parseBoardBrowser(text string, start *regexp.Regexp, hint error) (board string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := start.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	board, err = boardBrowserTarget(text, prefix, hint)
	return board, true, err
}

func boardBrowserTarget(text, prefix string, hint error) (string, error) {
	target := browserBoardName.FindStringSubmatch(text[len(prefix):])
	if target != nil && clean(text) == text {
		if board, ok := taskQuestionName(target[1]); ok {
			return board, nil
		}
	}
	return "", hint
}
