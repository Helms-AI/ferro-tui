package studio

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	paneGuideRequest   = regexp.MustCompile(`(?i)^(?:please +)?(?:which panes can i customize|show pane bindings)[?.]?$`)
	panePickerPhrase   = regexp.MustCompile(`(?i)^(?:please\s+)?(?:show\s+([a-z]+)\s+pane\s+choices|restore\s+built-in\s+([a-z]+))(?:$|[\s;,:!?]|\.\s)`)
	paneDashboardStart = regexp.MustCompile(`(?i)^(?:please\s+)?use\s+dashboard(?:\s+|:)`)
	paneDestination    = regexp.MustCompile(`(?i)(?:^|\s)in\s+([^\s;,:!?]+)`)
)

func paneByLabel(label string) (paneContribution, bool) {
	for _, candidate := range builtins {
		if strings.EqualFold(candidate.Label, label) {
			return candidate, true
		}
	}
	return paneContribution{}, false
}

// Match display labels, never internal pane IDs. The existing Status route
// owns its picker and reset phrases, but dashboards can target Status too.
func parsePaneRequest(text string) (pane paneContribution, name string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	if choice := panePickerPhrase.FindStringSubmatch(text); choice != nil {
		target, ok := paneByLabel(choice[1] + choice[2])
		if !ok || target.ID == "status" {
			return paneContribution{}, "", false, nil
		}
		if choice[0] != text || clean(text) != text || strings.ContainsAny(text, ";,:!?") {
			return paneContribution{}, "", true, errors.New("Try “Show Tools pane choices”")
		}
		return target, "", true, nil
	}
	prefix := paneDashboardStart.FindString(text)
	if prefix == "" {
		return paneContribution{}, "", false, nil
	}
	args := text[len(prefix):]
	for _, dest := range paneDestination.FindAllStringSubmatchIndex(args, -1) {
		label := strings.TrimSuffix(args[dest[2]:dest[3]], ".")
		target, ok := paneByLabel(label)
		if !ok {
			continue
		}
		name = strings.TrimSpace(args[:dest[0]])
		if name == "" || utf8.RuneCountInString(name) > 80 || dest[2]+len(label) != len(args) ||
			strings.HasSuffix(prefix, ":") || strings.HasPrefix(name, ":") || clean(text) != text {
			return paneContribution{}, "", true, errors.New("Try “Use dashboard Pulse in Tools”")
		}
		return target, name, true, nil
	}
	return paneContribution{}, "", false, nil
}
