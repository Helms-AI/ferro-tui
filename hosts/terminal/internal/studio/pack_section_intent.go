package studio

import (
	"errors"
	"regexp"
	"strings"
)

const sectionTitlePattern = `("[^"]+"|[\pL\pN][\pL\pN\pM _-]*)`

var packSectionStart = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+pack\s+template\b`)
var packSectionTarget = regexp.MustCompile(`(?i)^ +` + sectionTitlePattern + ` +as +a +section\.?$`)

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
		if title, ok := sectionTitle(target[1]); ok {
			return title, true, nil
		}
	}
	return "", true, errors.New(`Add pack template "QA" as a section`)
}

func sectionTitle(raw string) (string, bool) {
	quoted := strings.HasPrefix(raw, `"`)
	title := strings.TrimSpace(strings.Trim(raw, `"`))
	return title, title != "" && len(title) <= 80 && (quoted || !compoundSection.MatchString(title))
}
