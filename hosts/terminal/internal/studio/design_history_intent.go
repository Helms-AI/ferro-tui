package studio

import "regexp"

var (
	dashboardHistoryStart = designHistoryStart("dashboard")
	workflowHistoryStart  = designHistoryStart(`(?:workflow|form)`)
)

func designHistoryStart(kind string) *regexp.Regexp {
	const prefix = `(?i)^(?:please\s+)?`
	const boundary = `(?:\s+|[:;,!?]|$)`
	direct := `(?:show\s+history\s+for|compare\s+versions\s+of)\s+` + kind + boundary
	// A bare “Show workflow history” also needs a local name correction.
	history := `show\s+` + kind + `\s+history(?:\s+for` + boundary + `|[:;,!?]|$)`
	return regexp.MustCompile(prefix + `(?:` + direct + `|` + history + `)`)
}

func parseDashboardHistory(text string) (name string, matched bool, err error) {
	return namedModRequest(text, dashboardHistoryStart, "Show history for dashboard Quality")
}

func parseWorkflowHistory(text string) (name string, matched bool, err error) {
	return namedModRequest(text, workflowHistoryStart, "Show history for workflow Release gate")
}
