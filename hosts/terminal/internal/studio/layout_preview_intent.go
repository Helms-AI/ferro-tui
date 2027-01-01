package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	layoutPreviewStart = regexp.MustCompile(`(?i)^(?:please\s+)?preview\s+(saved\s+)?layout(?:\s+|[:;,!?]|$)`)
	errPreviewLayout   = errors.New("Try “Preview layout Morning Review”")
)

func parseLayoutPreview(text string) (name string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := layoutPreviewStart.FindStringSubmatch(text)
	if prefix == nil {
		return "", false, nil
	}
	if clean(text) != text || strings.ContainsAny(prefix[0], ":;,!?") {
		return "", true, errPreviewLayout
	}
	name = strings.TrimSpace(text[len(prefix[0]):])
	if prefix[1] == "" && layoutInspectProse.MatchString(name) {
		return "", false, nil
	}
	if !validLayoutName(name) || layoutSaveClause.MatchString(name) {
		return "", true, errPreviewLayout
	}
	return name, true, nil
}
