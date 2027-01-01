package studio

import (
	"regexp"
	"strings"
)

var dashboardLauncherPhrase = regexp.MustCompile(`(?i)^(?:please +)?(?:build|create) +(?:me +)?a +(?:dashboard +launcher|launcher +for +my +saved +dashboards)[.!]?$`)

func dashboardLauncherRequest(text string) bool {
	return dashboardLauncherPhrase.MatchString(strings.TrimSpace(text))
}
