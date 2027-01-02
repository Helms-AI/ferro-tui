package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	tableAppendStart     = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+` + replyTableReference + `(?:\s+to(?:\s+dashboard(?:\s+|$)|\s+|$)|$)`)
	tableAppendNames     = regexp.MustCompile(`^` + sectionTitlePattern + ` +(?i:as) +` + sectionTitlePattern + `$`)
	tableAppendDelimiter = regexp.MustCompile(`(?i)(?:^| )(?:as|to)(?: |$)`)
	errTableAppend       = errors.New("Try “Add this table to Project board as Services”")
)

func parseTableAppend(text string) (board, title string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := tableAppendStart.FindString(text)
	if prefix == "" {
		return "", "", false, nil
	}
	names := tableAppendNames.FindStringSubmatch(text[len(prefix):])
	if names == nil || clean(text) != text {
		return "", "", true, errTableAppend
	}
	board, boardOK := tableAppendName(names[1])
	title, titleOK := tableAppendName(names[2])
	if !boardOK || !titleOK {
		return "", "", true, errTableAppend
	}
	return board, title, true, nil
}

// Quote a name containing a second destination or title delimiter.
func tableAppendName(raw string) (string, bool) {
	if !strings.HasPrefix(raw, `"`) && tableAppendDelimiter.MatchString(raw) {
		return "", false
	}
	return sectionTitle(raw)
}
