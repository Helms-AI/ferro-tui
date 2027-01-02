package studio

import (
	"errors"
	"regexp"
	"strings"
)

var savedLinkStart = regexp.MustCompile(`(?i)^(?:please\s+)?(add|remove)\s+(?:(?:a|the)\s+)?link\s+to\s+(?:the\s+)?saved\s+(workflow|dashboard)\b`)

// Resolve only explicit saved names. Raw ID links can target Mods that are
// not installed yet and must pass through unchanged.
func (w *workspace) resolveSavedLink(instruction string) (string, error) {
	text := strings.TrimSuffix(strings.TrimSpace(instruction), ".")
	match := savedLinkStart.FindStringSubmatch(text)
	if match == nil {
		return instruction, nil
	}
	hint := errors.New("Try “Add a link to saved workflow Weekly Review”")
	kind := strings.ToLower(match[2])
	if clean(instruction) != instruction {
		return "", hint
	}
	raw := text[len(match[0]):]
	tail := ""
	if suffix := tabComponentTarget.FindStringIndex(raw); suffix != nil {
		if !strings.EqualFold(match[1], "add") {
			return "", hint
		}
		raw, tail = raw[:suffix[0]], raw[suffix[0]:]
	}
	id, err := w.savedLinkID(kind, raw)
	if err != nil {
		return "", err
	}
	resolved := match[1] + " a link to " + kind + " " + id + tail
	if tail != "" {
		if _, _, matched, err := requestedTabComponent(resolved); !matched || err != nil {
			return "", hint
		}
	}
	return resolved, nil
}

func (w *workspace) savedLinkID(kind, raw string) (string, error) {
	name := tabMoveTitle.FindStringSubmatch(raw)
	if name == nil {
		return "", errors.New("Use one saved " + kind + " name or ID")
	}
	source, ok := sectionTitle(name[1])
	if !ok {
		return "", errors.New("Use one saved " + kind + " name or ID")
	}
	verify := w.verifiedWorkflowSource
	if kind == "dashboard" {
		verify = w.verifiedDashboardSource
	}
	e, err := verify(source)
	if err != nil {
		return "", err
	}
	return e.ID, nil
}
