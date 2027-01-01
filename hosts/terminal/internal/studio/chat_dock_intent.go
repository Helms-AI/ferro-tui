package studio

import (
	"regexp"
	"strings"
)

// Match a complete pane move so instructions about another app, or a
// second action in the same message, stay together in ordinary Chat.
var chatDockPhrase = regexp.MustCompile(`(?i)^(?:please +)?move +(?:the +)?chat +(?:pane +)?to +the +(left|right|top|bottom)\.?$`)

func parseChatDock(text string) (side string, matched bool) {
	match := chatDockPhrase.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return "", false
	}
	side = strings.ToLower(match[1])
	switch side {
	case "top":
		return "above", true
	case "bottom":
		return "below", true
	default:
		return side, true
	}
}
