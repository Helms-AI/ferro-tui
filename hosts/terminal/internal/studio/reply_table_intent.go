package studio

import (
	"errors"
	"regexp"
	"strings"
)

const replyTableReference = `(?:this|the\s+last)\s+table`

var (
	replyTableStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:turn\s+` + replyTableReference + `\s+into\s+a\s+searchable\s+mod|make\s+` + replyTableReference + `\s+searchable)\b`)
	replyTableTitle = regexp.MustCompile(`(?i)^ +(?:called|named) +` + sectionTitlePattern + `$`)
	errReplyTable   = errors.New("Try “Turn this table into a searchable Mod called Services”")
)

func parseReplyTable(text string) (title string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := replyTableStart.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	if clean(text) != text {
		return "", true, errReplyTable
	}
	if text == prefix {
		return "Chat table", true, nil
	}
	if name := replyTableTitle.FindStringSubmatch(text[len(prefix):]); name != nil {
		if title, ok := sectionTitle(name[1]); ok {
			return title, true, nil
		}
	}
	return "", true, errReplyTable
}
