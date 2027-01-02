package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	modActivationStart = regexp.MustCompile(`(?i)^(?:please\s+)?(enable|disable)\s+mod(?:\s+|[:;,!?]|$)`)
	modChatAccess      = regexp.MustCompile(`(?i)\b(?:(?:in|for|to|via|through|from|within)\s+(?:the\s+)?chat|chat\s+(?:access|permissions?|integration|use|tools?))\b`)
)

func parseModActivation(text string) (name string, enable, matched bool, err error) {
	text = strings.TrimSpace(text)
	prefix := modActivationStart.FindStringSubmatch(strings.TrimSuffix(text, "."))
	if prefix == nil {
		return "", false, false, nil
	}
	// Chat access has a separate consent flow, even if the phrase could
	// also be a display name.
	if modChatAccess.MatchString(text[len(prefix[0]):]) {
		return "", false, true, errors.New("Mod activation is separate from Chat access · manage access in F9")
	}
	name, _, err = namedModRequest(text, modActivationStart, "Enable Mod Release gate")
	if err != nil {
		return "", false, true, err
	}
	return name, strings.EqualFold(prefix[1], "enable"), true, nil
}
