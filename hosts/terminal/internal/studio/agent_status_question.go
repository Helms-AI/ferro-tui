package studio

import (
	"regexp"
	"strings"
)

var agentStatusPhrase = regexp.MustCompile(`(?i)^(?:please,? +)?(?:what are my agents doing|which agents are running|show (?:agent activity|running agents))[?.!]?$`)

func agentStatusQuestion(text string) bool {
	return agentStatusPhrase.MatchString(strings.TrimSpace(text))
}
