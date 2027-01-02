package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	tabShortcutStart  = regexp.MustCompile(`(?i)^(?:please\s+)?(set|clear)\s+shortcut\b`)
	tabShortcutTarget = regexp.MustCompile(`^(?: +([a-z]))? +(?i:for +(?:(this) +)?tab)\b(.*)$`)
	errTabShortcut    = errors.New("Try “Set shortcut g for tab Git” or “Clear shortcut for this tab”")
)

func requestedTabShortcut(text string) (title, key string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	start := tabShortcutStart.FindStringSubmatch(text)
	if start == nil {
		return "", "", false, nil
	}
	target := tabShortcutTarget.FindStringSubmatch(text[len(start[0]):])
	if target == nil || clean(text) != text || strings.EqualFold(start[1], "set") != (target[1] != "") {
		return "", "", true, errTabShortcut
	}
	if target[2] != "" {
		if target[3] == "" {
			return "", target[1], true, nil
		}
	} else if raw := tabMoveTitle.FindStringSubmatch(target[3]); raw != nil {
		if title, ok := sectionTitle(raw[1]); ok {
			return title, target[1], true, nil
		}
	}
	return "", "", true, errTabShortcut
}
