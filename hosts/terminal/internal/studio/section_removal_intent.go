package studio

import (
	"errors"
	"regexp"
	"strings"
)

var sectionRemovalStart = regexp.MustCompile(`(?i)^(?:please\s+)?remove\s+section\b`)
var sectionRemovalTarget = regexp.MustCompile(`^ +` + sectionTitlePattern + `\.?$`)

// Only remove by title. Require quotes for a literal "All" so a request
// that sounds like bulk removal cannot target a single section by mistake.
func requestedSectionRemoval(text string) (title string, matched bool, err error) {
	text = strings.TrimSpace(text)
	prefix := sectionRemovalStart.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	target := sectionRemovalTarget.FindStringSubmatch(text[len(prefix):])
	if target != nil && clean(text) == text && !strings.EqualFold(strings.TrimSpace(target[1]), "all") {
		if title, ok := sectionTitle(target[1]); ok {
			return title, true, nil
		}
	}
	return "", true, errors.New(`Try Remove section "Mod operations"`)
}
