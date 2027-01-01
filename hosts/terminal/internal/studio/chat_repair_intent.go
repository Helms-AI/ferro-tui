package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	repairModStart        = regexp.MustCompile(`(?i)^(?:please\s+)?repair\s+mod(?:\s+|[:;,!?]|$)`)
	repairModName         = regexp.MustCompile(`^[\pL\pN][\pL\pN\pM _-]*$`)
	repairModContinuation = regexp.MustCompile(`(?i) (?:and|then|also|or)(?: |$)`)
)

// Keep explicit repair requests local even when the target needs correction.
func parseRepairMod(text string) (name string, matched bool, err error) {
	return namedModRequest(text, repairModStart, "Repair Mod Greeting")
}

func namedModRequest(text string, start *regexp.Regexp, example string) (name string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := start.FindString(text)
	if prefix == "" {
		return "", false, nil
	}
	name = strings.TrimSpace(text[len(prefix):])
	if len(name) > 80 || !strings.HasSuffix(prefix, " ") || clean(text) != text || !repairModName.MatchString(name) || repairModContinuation.MatchString(name) {
		return "", true, errors.New("Try “" + example + "” with one Mod name or ID")
	}
	return name, true, nil
}
