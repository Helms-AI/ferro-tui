package studio

import (
	"errors"
	"regexp"
	"strings"
)

const replyTableReference = `(?:this|the\s+last)\s+table`

var (
	replyTableStart  = regexp.MustCompile(`(?i)^(?:please\s+)?(?:turn\s+` + replyTableReference + `\s+into\s+a\s+searchable\s+mod|make\s+` + replyTableReference + `\s+searchable)\b`)
	replyDesignTitle = regexp.MustCompile(`(?i)^ +(?:called|named) +` + sectionTitlePattern + `$`)
	errReplyTable    = errors.New("Try “Turn this table into a searchable Mod called Services”")
)

func parseReplyTable(text string) (title string, matched bool, err error) {
	return parseReplyDesign(text, replyTableStart, "Chat table", errReplyTable)
}

func parseReplyDesign(text string, start *regexp.Regexp, fallback string, invalid error) (string, bool, error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := start.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	if clean(text) != text {
		return "", true, invalid
	}
	if text == prefix {
		return fallback, true, nil
	}
	if name := replyDesignTitle.FindStringSubmatch(text[len(prefix):]); name != nil {
		if title, ok := sectionTitle(name[1]); ok {
			return title, true, nil
		}
	}
	return "", true, invalid
}
