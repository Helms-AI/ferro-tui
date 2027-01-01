package studio

import (
	"regexp"
	"strings"
)

var workflowLauncherPhrase = regexp.MustCompile(`(?i)^(?:please +)?(?:build|create) +(?:me +)?a +(?:workflow +(?:dashboard|launcher)|dashboard +for +my +saved +workflows)[.!]?$`)

func workflowLauncherRequest(text string) bool {
	return workflowLauncherPhrase.MatchString(strings.TrimSpace(text))
}
