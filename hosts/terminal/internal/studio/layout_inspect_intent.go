package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	layoutInspectStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:check|inspect)\s+(saved\s+)?layout(?:\s+|[:;,!?]|$)`)
	layoutInspectProse = regexp.MustCompile(`(?i)^(?:of|in|for|on) `)
	errInspectLayout   = errors.New("Try “Inspect layout Morning Review”")
)

func parseLayoutInspect(text string) (name string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := layoutInspectStart.FindStringSubmatch(text)
	if prefix == nil {
		return "", false, nil
	}
	name = strings.TrimSpace(text[len(prefix[0]):])
	if clean(text) != text || strings.ContainsAny(prefix[0], ":;,!?") {
		return "", true, errInspectLayout
	}
	// “Check layout of this page” is ordinary prose. Use “saved layout”
	// to explicitly select a name that begins with a preposition.
	if prefix[1] == "" && layoutInspectProse.MatchString(name) {
		return "", false, nil
	}
	if !validLayoutName(name) || layoutSaveClause.MatchString(name) {
		return "", true, errInspectLayout
	}
	return name, true, nil
}
