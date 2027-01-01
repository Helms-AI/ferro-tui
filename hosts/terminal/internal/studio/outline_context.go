package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Only host-owned descriptions may enter an agent question. Outline labels,
// live hints and resolved links can contain private workspace information.
func (w *workspace) outlineContext(item mod.DashboardItem) string {
	switch item.Kind {
	case "button":
		label, ok := mod.DashboardActionLabel(item.Action)
		if !ok {
			return ""
		}
		cmd, ok := w.lookup(string(item.Action))
		if !ok {
			return ""
		}
		switch cmd.Risk {
		case "inspect":
			return "Button · " + label + " · Runs on selection"
		case "execute", "write":
			return "Button · " + label + " · Approval required"
		}
	case "metric":
		if purpose := outlineMetrics[item.Binding]; purpose != "" {
			if metric, ok := mod.LookupMetric(item.Binding); ok {
				return "Metric · " + metric.Discovery + " · " + purpose
			}
		}
	case "navigate":
		if link, ok := linkedDestination(item.Destination); ok {
			if link.dashboard {
				return "Link · Opens a saved dashboard"
			}
			return "Link · Opens a saved workflow"
		}
		if purpose := outlineDestinations[item.Destination]; purpose != "" {
			if label, ok := mod.DestinationLabel(item.Destination); ok {
				return "Link · " + label + " · " + purpose
			}
		}
	case "metrics":
		if _, ok := mod.DashboardTarget(item.Destination); ok {
			return "Shared metrics · Shows metrics from another dashboard"
		}
	case "text":
		return "Text · Shows a saved message"
	case "list":
		return "List · Shows a saved list of items"
	case "table":
		return "Table · Shows saved rows and columns"
	case "tabs":
		return "Tabs · Shows one group at a time"
	case "group":
		return "Group · Arranges related items together"
	}
	return ""
}
