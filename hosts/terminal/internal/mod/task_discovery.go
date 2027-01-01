package mod

import "slices"

// OffersTasks filters previously validated catalog entries without opening a
// dashboard. A link-only starter is discoverable only in the unfiltered list.
func (m Manifest) OffersTasks(scope TaskScope) bool {
	statuses, known := taskStatuses[scope]
	if !known || m.SchemaVersion != dashboardVersion {
		return false
	}

	var table Component
	linked := false
	ambiguous := hasDashboardComponent(m.View, func(node Component) bool {
		if isTaskTable(&node) {
			if table.Kind != "" {
				return true
			}
			table = node
		} else if scope == "" && !linked && node.Kind == dashboardNavigate {
			_, linked = TaskDestination(DestinationID(node.Value))
		}
		return false
	})
	if ambiguous {
		return false
	}
	if table.Kind == "" {
		return linked
	}
	columns := taskColumns()
	if table.Label != taskTableLabel || !slices.Equal(table.Columns, columns) || len(table.Rows) == 0 || len(table.Rows) > dashboardMaxRows {
		return false
	}
	matched := false
	for _, row := range table.Rows {
		if len(row) != len(columns) {
			return false
		}
		matched = matched || slices.Contains(statuses, row[1])
	}
	return matched && table.validateTasks() == nil
}
