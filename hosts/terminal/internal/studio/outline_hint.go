package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Use host descriptions and the last local scan. Selecting an outline row
// must never load a file, read a metric value or invoke the component.
func (w *workspace) outlineHint(ownerID string, item mod.DashboardItem) string {
	switch item.Kind {
	case "button":
		id := string(item.Action)
		cmd, ok := w.lookup(id)
		if _, allowed := mod.DashboardActionLabel(item.Action); !ok || !allowed {
			return "Unavailable"
		}
		policy := "Approval required"
		switch cmd.Risk {
		case "inspect":
			policy = "Runs on selection"
		case "execute", "write":
		default:
			return "Unavailable"
		}
		status := "Ready"
		if !w.ready[id] {
			status = "Unavailable"
		} else if w.busy != "" {
			status = "Busy"
		}
		return status + " · " + policy
	case "navigate":
		if link, ok := linkedDestination(item.Destination); ok {
			_, status := w.resolveLink(link)
			if link.dashboard {
				return "Open dashboard · " + status
			}
			return "Open workflow · " + status
		}
		return outlineDestinations[item.Destination]
	case "metrics":
		id, ok := mod.DashboardTarget(item.Destination)
		if !ok {
			return "Shared metrics · Unavailable"
		}
		_, status := w.metricSource(ownerID, id)
		return "Shared metrics · " + status
	case "metric":
		return outlineMetrics[item.Binding]
	case "group":
		return "Arranges related items together"
	case "tabs":
		return "Shows one group at a time"
	case "text":
		return "Shows a saved message"
	case "list":
		return "Shows a saved list of items"
	case "table":
		return "Shows saved rows and columns"
	}
	return ""
}

var outlineDestinations = map[mod.DestinationID]string{
	mod.DestinationPausedMods:      "Find Mods that need attention",
	mod.DestinationSavedDashboards: "Browse saved dashboards",
	mod.DestinationSavedWorkflows:  "Browse saved workflows",
	mod.DestinationAgents:          "Choose an agent",
	mod.DestinationRuns:            "Review recent runs",
	mod.DestinationAgentStatus:     "See which agents are working",
	mod.DestinationAskAgents:       "Draft a question for agents",
	mod.DestinationOpenTasks:       "Browse unfinished tasks on this dashboard",
	mod.DestinationActiveTasks:     "Browse work in progress on this dashboard",
	mod.DestinationPendingTasks:    "Browse tasks to start on this dashboard",
	mod.DestinationCompletedTasks:  "Browse finished tasks on this dashboard",
	mod.DestinationProjectTasks:    "Browse this dashboard’s tasks",
	mod.DestinationSearchTables:    "Search this dashboard’s tables",
	mod.DestinationProjectFiles:    "Browse files in this project",
	mod.DestinationThemes:          "Compare host colors before applying",
	mod.DestinationSavedLayouts:    "Preview or switch workspace layouts",
}

var outlineMetrics = map[mod.MetricID]string{
	mod.MetricFiles:         "Counts Ferro files in this project",
	mod.MetricTools:         "Counts ready tools out of all tools",
	mod.MetricCheck:         "Shows the last check result",
	mod.MetricTest:          "Shows the last test result",
	mod.MetricBuild:         "Shows the last build result",
	mod.MetricBranch:        "Shows the current Git branch",
	mod.MetricOperation:     "Shows the active Git operation",
	mod.MetricAgents:        "Counts active agent requests",
	mod.MetricAgentActivity: "Groups active requests by phase",
	mod.MetricModsReady:     "Counts available Mods",
	mod.MetricModsPaused:    "Counts Mods that need attention",
	mod.MetricModsDisabled:  "Counts disabled Mods",
}
