package studio

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	showPaneChoices    = regexp.MustCompile(`(?i)^(?:please\s+)?show\s+`)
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
	if pane, name, matched, err := paneReplacement(text); matched {
		return pane, name, true, err
	}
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

var (
	paneReplaceStart     = regexp.MustCompile(`(?i)^(?:please\s+)?replace\s+(?:the\s+)?(?:current\s+)?(?:(project)\s+explorer|([a-z]+)\s+pane)\s+with(?:\s+dashboard\b|$)`)
	paneRestoreExplorer  = regexp.MustCompile(`(?i)^(?:please\s+)?restore\s+(?:the\s+)?(?:built-in\s+)?project\s+explorer\b`)
	paneExtraInstruction = regexp.MustCompile(`(?i)^(?:and|or|then|also)\b`)
	errPaneReplace       = errors.New("Try “Replace the Tools pane with dashboard Pulse”")
)

func paneReplacement(text string) (paneContribution, string, bool, error) {
	if prefix := paneRestoreExplorer.FindString(text); prefix != "" {
		if text == prefix && clean(text) == text {
			target, ok := paneByLabel("Project")
			return target, "", ok, nil
		}
		if rest := strings.TrimSpace(text[len(prefix):]); paneExtraInstruction.MatchString(rest) || strings.ContainsAny(rest, ";\n") {
			return paneContribution{}, "", true, errors.New("Try “Restore the built-in project explorer”")
		}
	}
	start := paneReplaceStart.FindStringSubmatch(text)
	if start == nil {
		return paneContribution{}, "", false, nil
	}
	target, ok := paneByLabel(start[1] + start[2])
	if !ok {
		return paneContribution{}, "", true, errPaneReplace
	}
	raw := text[len(start[0]):]
	name := strings.TrimSpace(raw)
	if !strings.HasPrefix(raw, " ") || name == "" || utf8.RuneCountInString(name) > 80 || clean(text) != text || strings.ContainsAny(name, ";,:!?&|") || strings.Contains(name, ". ") || compoundSection.MatchString(name) {
		return paneContribution{}, "", true, errPaneReplace
	}
	return target, name, true, nil
}
