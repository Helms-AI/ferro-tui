package mod

import "errors"

// DashboardComponentExample builds one editable preview using only host capabilities.
func DashboardComponentExample(kind string) (Manifest, error) {
	metric := func(id MetricID) Component { return Component{Kind: dashboardMetric, Binding: string(id)} }
	node := Component{Kind: kind}
	var title string
	switch kind {
	case dashboardGroup:
		title = "Build and test"
		node.Value = "horizontal"
		node.Children = []Component{metric(MetricBuild), metric(MetricTest)}
	case dashboardTabs:
		title = "Project overview"
		node.Children = []Component{
			{Kind: dashboardGroup, Label: "Git", Shortcut: "g", Children: []Component{metric(MetricBranch), metric(MetricOperation)}},
			{Kind: dashboardGroup, Label: "Checks", Shortcut: "c", Children: []Component{metric(MetricCheck), metric(MetricTest)}},
		}
	case dashboardText:
		title = "Review reminder"
		node.Value = "Before requesting review, explain how to reproduce the bug and verify the fix."
	case dashboardMetricsRef:
		title = "Shared metrics"
		node.Value = "dashboard:project-pulse"
	case dashboardMetric:
		title = "Current branch"
		node = metric(MetricBranch)
	case dashboardList:
		title = "Review checklist"
		node.Rows = [][]string{{"Read the diff"}, {"Check error handling"}, {"Look for a regression test"}}
	case dashboardTable:
		title = "Test plan"
		node.Columns = []string{"Case", "Verify"}
		node.Rows = [][]string{{"Empty input", "Show guidance"}, {"Valid input", "Save once"}, {"Retry", "Avoid duplicates"}}
	case dashboardButton:
		title = "Run tests"
		node.Action = dashboardTest
	case dashboardNavigate:
		title = "Run history"
		node.Value = string(DestinationRuns)
	default:
		return Manifest{}, errors.New("Choose a supported dashboard component")
	}
	return Dashboard(title, []Component{node})
}
