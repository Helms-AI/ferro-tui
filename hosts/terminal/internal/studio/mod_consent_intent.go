package studio

import (
	"errors"
	"regexp"
	"strings"
)

var modConsentStart = regexp.MustCompile(`(?i)^(?:please\s+)?(grant|revoke)\s+chat\s+access\s+(?:(to|for|from)\s+)?mod(?:\s+|[:;,!?]|$)`)

// Only explicit Mod consent requests enter the access review. Never infer
// a permission change from an activation request or an incomplete phrase.
func parseModConsent(text string) (name string, grant, matched bool, err error) {
	text = strings.TrimSpace(text)
	prefix := modConsentStart.FindStringSubmatch(strings.TrimSuffix(text, "."))
	if prefix == nil {
		return "", false, false, nil
	}
	grant = strings.EqualFold(prefix[1], "grant")
	example := "Revoke Chat access for Mod Release gate"
	if grant {
		example = "Grant Chat access to Mod Release gate"
	}
	prep := strings.ToLower(prefix[2])
	if grant && prep != "to" || !grant && prep != "for" && prep != "from" {
		return "", false, true, errors.New("Try “" + example + "”")
	}
	name, _, err = namedModRequest(text, modConsentStart, example)
	if err != nil {
		return "", false, true, err
	}
	return name, grant, true, nil
}
