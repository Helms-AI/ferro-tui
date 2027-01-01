package studio

import (
	"errors"
	"regexp"
	"strings"
)

var packSectionStart = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+pack\s+template\b`)
var packSectionTarget = regexp.MustCompile(`(?i)^ +("[^"]+"|[\pL\pN][\pL\pN\pM _-]*) +as +a +section\.?$`)

// Keep pack names local even when a request is incomplete. Quotes let a
// title contain punctuation or conjunctions without accepting another edit.
func requestedPackSection(text string) (title string, matched bool, err error) {
	text = strings.TrimSpace(text)
	prefix := packSectionStart.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	target := packSectionTarget.FindStringSubmatch(text[len(prefix):])
	if target != nil && clean(text) == text {
		quoted := strings.HasPrefix(target[1], `"`)
		title = strings.TrimSpace(strings.Trim(target[1], `"`))
		if title != "" && len(title) <= 80 && (quoted || !compoundSection.MatchString(title)) {
			return title, true, nil
		}
	}
	return "", true, errors.New(`Add pack template "QA" as a section`)
}
