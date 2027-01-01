package studio

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Summarize the design, including inactive tabs, without reading live data
// or using the author's labels to describe host actions.
func (review dependencyReview) dashboardReviewDetails(m mod.Manifest) []string {
	caps := mod.DashboardCapabilities()
	if m.SchemaVersion != caps.SchemaVersion {
		return nil
	}
	counts := countDesign(m)
	var lines []string
	for _, action := range caps.Actions {
		if counts.totals["action:"+action] == 0 {
			continue
		}
		label, _ := mod.DashboardActionLabel(mod.DashboardActionID(action))
		prefix := "Approval required · "
		if action == "check" { // The host runs inspection tools on selection.
			prefix = "Runs on selection · "
		}
		lines = append(lines, prefix+label)
	}
	if counts.totals["tabs"] > 0 {
		lines = append(lines, fmt.Sprintf("Tabs · %d", dashboardReviewTabCount(m.View)))
	}
	if count := reviewTaskCount(m.View); count > 0 {
		lines = append(lines, fmt.Sprintf("Tasks saved in manifest · %d", count))
	}
	var metrics []string
	for _, binding := range caps.Bindings {
		id := mod.MetricID(binding)
		if counts.metrics[id] > 0 {
			metric, _ := mod.LookupMetric(id)
			metrics = append(metrics, metric.Discovery)
		}
	}
	if len(metrics) > 0 {
		lines = append(lines, "Metrics · "+strings.Join(metrics, ", "))
	}
	if len(review.projections) > 0 {
		lines = append(lines, "Shared metrics")
		lines = append(lines, review.projections...)
		lines = append(lines, "Direct sources only · readings update after save")
	} else if counts.totals["metrics"] > 0 {
		sources := slices.DeleteFunc(slices.Collect(m.MetricReferences()), func(id string) bool {
			return review.unavailable[linkedMod{id: id, dashboard: true, metrics: true}]
		})
		if len(sources) > 0 {
			lines = append(lines, "Shared metrics · "+strings.Join(sources, ", "),
				fmt.Sprintf("First %d distinct host metrics per dashboard in layout order", caps.MaxProjectedMetrics),
				"Direct sources only · preview does not load them")
		}
	}
	for _, dest := range mod.DashboardDestinations(m) {
		if link, ok := linkedDestination(mod.DestinationID(dest)); ok && review.unavailable[link] {
			continue
		}
		if counts.totals["link:"+dest] > 0 {
			label, _ := mod.DestinationLabel(mod.DestinationID(dest))
			lines = append(lines, "Opens · "+dashboardLinkLabels(mod.DestinationID(dest), label, "").surface)
		}
	}
	if len(lines) == 0 {
		var content []string
		for _, kind := range []string{"Text", "List", "Table"} {
			if counts.totals[strings.ToLower(kind)] > 0 {
				content = append(content, kind)
			}
		}
		if len(content) > 0 {
			lines = append(lines, "Dashboard content · "+strings.Join(content, ", "))
		}
	}
	return lines
}

func dashboardReviewTabCount(view []mod.Component) int {
	total := 0
	for _, c := range view {
		if c.Kind == "tabs" {
			total += len(c.Children)
		}
		total += dashboardReviewTabCount(c.Children)
	}
	return total
}

func reviewTaskCount(view []mod.Component) int {
	count := 0
	for _, c := range view {
		if c.Kind == "table" && c.Label == "Tasks" {
			count += len(c.Rows)
		}
		count += reviewTaskCount(c.Children)
	}
	return count
}
