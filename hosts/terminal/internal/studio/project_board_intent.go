package studio

import (
	"regexp"
	"strings"
)

// Require “management” for a workspace or Mod so project creation and
// general Mod design requests keep their existing routes.
var projectBoardPhrase = regexp.MustCompile(`(?i)^(?:please +)?(?:build|create|make) +(?:me +)?a +project +(?:(?:management +)?(?:board|dashboard)|management +(?:workspace|mod))(?: +beside +chat)?[.!]?$`)

func isProjectBoardRequest(text string) bool {
	return projectBoardPhrase.MatchString(strings.TrimSpace(text))
}
