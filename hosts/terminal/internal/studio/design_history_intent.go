package studio

import "regexp"

var dashboardHistoryStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:(?:show\s+history\s+for\s+dashboard|compare\s+versions\s+of\s+dashboard|show\s+dashboard\s+history\s+for)(?:\s+|[:;,!?]|$)|show\s+dashboard\s+history(?:[:;,!?]|$))`)

func parseDashboardHistory(text string) (name string, matched bool, err error) {
	return namedModRequest(text, dashboardHistoryStart, "Show history for dashboard Quality")
}
