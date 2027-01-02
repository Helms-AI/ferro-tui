package studio

import (
	"regexp"
	"strings"
)

var pausedModsPhrase = regexp.MustCompile(`(?i)^(?:please +)?(?:which mods (?:are paused|need attention)|show (?:broken|paused) mods)[?.]?$`)

func pausedModsRequest(text string) bool {
	return pausedModsPhrase.MatchString(strings.TrimSpace(text))
}
