package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	checklistAppendStart = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+(?:this|the\s+last)\s+checklist(?:\s+to(?:\s+dashboard(?:\s+|$)|\s+|$)|$)`)
	errChecklistAppend   = errors.New("Try “Add this checklist to Project board”")
)

func parseChecklistAppend(text string) (board string, matched bool, err error) {
	board, matched, err = parseBoardBrowser(text, checklistAppendStart, errChecklistAppend)
	// Keep a second destination ambiguous unless it is inside a quoted name.
	if matched && err == nil && templateTo.MatchString(board) && !strings.HasSuffix(strings.TrimSuffix(strings.TrimSpace(text), "."), `"`) {
		return "", true, errChecklistAppend
	}
	return board, matched, err
}
