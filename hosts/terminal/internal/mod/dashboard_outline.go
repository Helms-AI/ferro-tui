package mod

import (
	"errors"
	"strings"
)

// DashboardPart represents one component in a dashboard's structural outline.
// Top-level parts have depth zero.
type DashboardPart struct {
	Depth         int
	Label, Detail string
}

var partTitles = map[string]string{
	dashboardGroup: "Group",
	dashboardTabs:  "Tabs",
	dashboardText:  "Text",
	dashboardList:  "List",
	dashboardTable: "Table",
}

// DashboardOutline lists all components in display order, including inactive
// tabs. It omits observations, text values, table columns and row data.
func DashboardOutline(m Manifest) ([]DashboardPart, error) {
	if m.SchemaVersion != dashboardVersion || Validate(m) != nil {
		return nil, errors.New("Choose a valid dashboard")
	}
	// Validation verifies that each button has exactly the host's action label.
	actions := make(map[string]string, len(m.Commands))
	for _, c := range m.Commands {
		actions[c.Action] = c.Label
	}
	var parts []DashboardPart
	var visit func([]Component, int)
	visit = func(view []Component, depth int) {
		for _, n := range view {
			row := DashboardPart{Depth: depth}
			switch n.Kind {
			case dashboardMetric:
				metric, _ := LookupMetric(MetricID(n.Binding))
				row.Label, row.Detail = metric.Discovery, "Live metric"
			case dashboardMetricsRef:
				row.Label, _ = DestinationLabel(DestinationID(n.Value))
				row.Detail = "Live metrics"
			case dashboardNavigate:
				row.Label, _ = DestinationLabel(DestinationID(n.Value))
				row.Detail = "Navigation"
			case dashboardButton:
				row.Label, row.Detail = actions[n.Action], "Action button"
			default:
				row.Label = partTitles[n.Kind]
				if !strings.ContainsAny(n.Label, "/\\") {
					row.Detail = n.Label
				}
			}
			parts = append(parts, row)
			visit(n.Children, depth+1)
		}
	}
	visit(m.View, 0)
	return parts, nil
}
