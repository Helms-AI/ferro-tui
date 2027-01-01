package studio

import (
	"regexp"
	"strings"
)

var projectExplorerPhrase = regexp.MustCompile(`(?i)^(?:please +)?(?:build|create|make) +(?:me +)?a +project +explorer(?: +mod)?(?: +beside +chat)?[.!]?$`)

func isProjectExplorerRequest(text string) bool {
	return projectExplorerPhrase.MatchString(strings.TrimSpace(text))
}
