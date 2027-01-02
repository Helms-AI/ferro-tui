package studio

import (
	"regexp"
	"strings"
)

var linkHealthPhrase = regexp.MustCompile(`(?i)^(?:please +)?(?:(?:which +dashboards +have|show +dashboards +with) +(?:broken|missing) +links|(?:check|show +(?:broken|missing)) +dashboard +links)[?.]?$`)

func linkHealthRequest(text string) bool {
	return linkHealthPhrase.MatchString(strings.TrimSpace(text))
}
