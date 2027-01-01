package studio

import (
	"regexp"
	"strings"
)

var (
	fixModStart = regexp.MustCompile(`(?i)^(?:please +)?fix +(?:manifest +for +)?mod +`)
	fixModProse = regexp.MustCompile(`(?i) (?:in|for|with|using|from|to) `)
)

// "Fix" opens one manifest. "Repair" is reserved for provider bindings.
func chatFixIntent(text string) (string, bool) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := fixModStart.FindString(text)
	if prefix == "" {
		return "", false
	}
	name := strings.TrimSpace(text[len(prefix):])
	if len(name) > 80 || !repairModName.MatchString(name) || repairModContinuation.MatchString(name) || fixModProse.MatchString(name) {
		return "", false
	}
	return name, true
}
