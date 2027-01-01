package studio

import (
	"errors"
	"regexp"
	"strings"
)

var metricReferenceStart = regexp.MustCompile(`(?i)^(?:please\s+)?(add|show|remove)\s+(?:live\s+)?metrics\s+from\s+dashboard(?:\s+|$)`)

func parseMetricReference(text string) (name string, remove, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := metricReferenceStart.FindStringSubmatch(text)
	if prefix == nil {
		return "", false, false, nil
	}
	remove = strings.EqualFold(prefix[1], "remove")
	target := text[len(prefix[0]):]
	if browserBoardName.MatchString(target) && clean(text) == text {
		if title, ok := sectionTitle(target); ok {
			return title, remove, true, nil
		}
	}
	if remove {
		return "", true, true, errors.New("Try “Remove live metrics from dashboard Pulse”")
	}
	return "", false, true, errors.New("Try “Add live metrics from dashboard Pulse”")
}
