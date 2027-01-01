package studio

import (
	"regexp"
	"strings"
)

var newExplorerReplacementPhrase = regexp.MustCompile(`(?i)^(?:please +)?replace +(?:the +)?(?:current +)?project +explorer +with +(?:something +better|a +new +(?:dashboard|one))[.!]?$`)

func isNewExplorerReplacement(text string) bool {
	return newExplorerReplacementPhrase.MatchString(strings.TrimSpace(text))
}
