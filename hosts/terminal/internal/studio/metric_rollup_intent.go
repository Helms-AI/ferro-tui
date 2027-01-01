package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var (
	metricRollupStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:build|create)\s+(?:me\s+)?a\s+dashboard\s+with\s+live\s+metrics\s+from\s+dashboard(s)?(?:\s+|$)`)
	// Consume a quoted name whole before considering separators.
	rollupItem      = regexp.MustCompile(`(?i)^("[^"]+"|[\pL\pN][\pL\pN\pM _-]*?)( *, *(?:and +)?| +and +|$)`)
	rollupAction    = regexp.MustCompile(`(?i)^(?:add|remove|run|save|delete|create|send|launch|open|execute|publish)(?: +|$)`)
	errMetricRollup = errors.New("Try “Build a dashboard with live metrics from dashboards Desk and Pulse”")
)

func parseMetricRollup(text string) (names []string, matched bool, err error) {
	raw := strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := metricRollupStart.FindStringSubmatch(raw)
	if prefix == nil {
		return nil, false, nil
	}
	if clean(text) != text {
		return nil, true, errMetricRollup
	}
	plural := prefix[1] != ""
	limit := mod.DashboardCapabilities().MaxMetricReferences
	names, ok := dashboardTitleList(raw[len(prefix[0]):], plural, limit)
	if !ok {
		return nil, true, errMetricRollup
	}
	return names, true, nil
}

func dashboardTitleList(rest string, plural bool, limit int) (names []string, ok bool) {
	afterAnd := false
	for {
		part := rollupItem.FindStringSubmatch(rest)
		if part == nil || len(names) >= limit || len(names) > 0 && rollupAction.MatchString(part[1]) {
			return nil, false
		}
		title, ok := sectionTitle(part[1])
		if !ok {
			return nil, false
		}
		names = append(names, title)
		if part[2] == "" {
			break
		}
		if !plural || afterAnd {
			return nil, false
		}
		afterAnd = strings.EqualFold(strings.Trim(part[2], ", "), "and")
		rest = rest[len(part[0]):]
	}
	if plural && len(names) < 2 {
		return nil, false
	}
	return names, true
}
