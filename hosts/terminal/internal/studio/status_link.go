package studio

import (
	"errors"
	"regexp"
	"strings"
)

var statusLinkStart = regexp.MustCompile(`(?i)^(?:please )?(add|remove) (?:(?:a|the) )?link to (?:my|the|the current) status (?:pane )?form\b`)

// Resolve a role or saved name once, before the ordinary destination and tab parsers.
// Only a stable ID enters the draft, never live form values.
func (w *workspace) resolveLocalLink(instruction string) (string, error) {
	text := strings.TrimSuffix(strings.TrimSpace(instruction), ".")
	match := statusLinkStart.FindStringSubmatch(text)
	if match == nil {
		return w.resolveSavedLink(instruction)
	}
	tail := text[len(match[0]):]
	suffix := tabComponentTarget.FindStringIndex(tail)
	validTab := strings.EqualFold(match[1], "add") && suffix != nil && suffix[0] == 0
	if clean(instruction) != instruction || tail != "" && !validTab {
		return "", errors.New("Try “Add a link to my Status form”")
	}
	e := w.boundForm(&node{Pane: "status"})
	if e == nil || !e.Current() {
		return "", errors.New("Choose a current Status form in F5 → Pane bindings")
	}
	return match[1] + " a link to workflow " + e.ID + tail, nil
}
