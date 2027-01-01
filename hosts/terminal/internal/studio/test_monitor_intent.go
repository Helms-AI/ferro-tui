package studio

import (
	"regexp"
	"strings"
)

var testMonitorPhrase = regexp.MustCompile(`(?i)^(?:please +)?(?:build|create|add) +(?:me +)?a +(?:test +(?:monitor|dashboard)|panel +showing +failing +tests)(?: +beside +chat)?[.!]?$`)

func isTestMonitorRequest(text string) bool {
	return testMonitorPhrase.MatchString(strings.TrimSpace(text))
}
