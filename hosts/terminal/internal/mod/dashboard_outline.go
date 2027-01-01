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

// DashboardItem identifies the host capability behind a structural outline row.
type DashboardItem struct {
	DashboardPart
	Kind        string
	Action      DashboardActionID
	Binding     MetricID
	Destination DestinationID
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
	var parts []DashboardPart
	err := walkDashboardItems(m, func(item DashboardItem) {
		parts = append(parts, item.DashboardPart)
	})
	return parts, err
}

// DashboardItems includes typed references without reading any linked Mod.
func DashboardItems(m Manifest) ([]DashboardItem, error) {
	var items []DashboardItem
	err := walkDashboardItems(m, func(item DashboardItem) {
		items = append(items, item)
	})
	return items, err
}

func walkDashboardItems(m Manifest, emit func(DashboardItem)) error {
	if m.SchemaVersion != dashboardVersion || Validate(m) != nil {
		return errors.New("Choose a valid dashboard")
	}
	var visit func([]Component, int)
	visit = func(view []Component, depth int) {
		for _, n := range view {
			row := DashboardItem{DashboardPart: DashboardPart{Depth: depth}, Kind: n.Kind}
			switch n.Kind {
			case dashboardMetric:
				row.Binding = MetricID(n.Binding)
				metric, _ := LookupMetric(row.Binding)
				row.Label, row.Detail = metric.Discovery, "Live metric"
			case dashboardMetricsRef, dashboardNavigate:
				row.Destination = DestinationID(n.Value)
				row.Label, _ = DestinationLabel(row.Destination)
				row.Detail = "Navigation"
				if n.Kind == dashboardMetricsRef {
					row.Detail = "Live metrics"
				}
			case dashboardButton:
				row.Action = DashboardActionID(n.Action)
				row.Label, _ = DashboardActionLabel(row.Action)
				row.Detail = "Action button"
			default:
				row.Label = partTitles[n.Kind]
				if !strings.ContainsAny(n.Label, "/\\") {
					row.Detail = n.Label
				}
			}
			emit(row)
			visit(n.Children, depth+1)
		}
	}
	visit(m.View, 0)
	return nil
}
