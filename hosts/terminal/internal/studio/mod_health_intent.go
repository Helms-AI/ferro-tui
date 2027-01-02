package studio

import "regexp"

var modHealthRequest = regexp.MustCompile(`(?i)^(?:please +)?(?:build +a +mod +health +dashboard|show +mod +health)[.!]?$`)
