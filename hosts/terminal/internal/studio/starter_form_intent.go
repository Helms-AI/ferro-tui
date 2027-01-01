package studio

import (
	"regexp"
	"strings"
)

var starterFormPhrase = regexp.MustCompile(`(?i)^(?:please +)?(?:build|create|design) +(?:me +)?(?:an? +)?(?:new +)?(greeting|status +report) +form\.?$`)

// Match the whole instruction so a local preview never drops extra requests.
func starterFormRequest(text string) (title string, matched bool) {
	match := starterFormPhrase.FindStringSubmatch(strings.TrimSpace(text))
	if match == nil {
		return "", false
	}
	if strings.EqualFold(match[1], "greeting") {
		return "Greeting", true
	}
	return "Status report", true
}
