package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var (
	tabMoveStart = regexp.MustCompile(`(?i)^(?:please\s+)?move\s+(?:(this)\s+)?tab\b`)
	tabMoveEnd   = regexp.MustCompile(`(?i) +(?:to +(?:the +)?)?(first|last|left|right)\.?$`)
	tabMoveTitle = regexp.MustCompile(`^ +` + sectionTitlePattern + `$`)
)

// Only “this tab” can omit the title. An incomplete named move must never
// fall back to whichever tab happens to be selected.
func requestedTabMove(text string) (title string, position mod.TabPosition, matched bool, err error) {
	text = strings.TrimSpace(text)
	start := tabMoveStart.FindStringSubmatch(text)
	if start == nil {
		return "", "", false, nil
	}
	args := text[len(start[0]):]
	end := tabMoveEnd.FindStringSubmatch(args)
	hint := errors.New(`Try “Move tab Review first” or “Move this tab left”`)
	if end == nil || clean(text) != text {
		return "", "", true, hint
	}
	raw := strings.TrimSuffix(args, end[0])
	position = mod.TabPosition(strings.ToLower(end[1]))
	if start[1] != "" {
		if raw != "" {
			return "", "", true, hint
		}
		return "", position, true, nil
	}
	if match := tabMoveTitle.FindStringSubmatch(raw); match != nil {
		if title, ok := sectionTitle(match[1]); ok {
			return title, position, true, nil
		}
	}
	return "", "", true, hint
}
