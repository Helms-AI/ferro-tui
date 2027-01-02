package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Use host capability names only. Never turn authored display text into a
// builder instruction, or suggest an edit the local parser cannot resolve.
func outlineRemoval(item mod.DashboardItem) string {
	switch item.Kind {
	case "button":
		label, ok := mod.DashboardActionLabel(item.Action)
		if !ok {
			return ""
		}
		text := "Remove the " + label + " button"
		if id, remove, matched, err := requestedButtonEdit(text); err == nil && matched && remove && id == item.Action {
			return text
		}
	case "metric":
		metric, ok := mod.LookupMetric(item.Binding)
		if !ok {
			return ""
		}
		text := "Remove the " + metric.Discovery + " metric"
		if id, matched, err := requestedMetricRemoval(text); err == nil && matched && id == item.Binding {
			return text
		}
	case "navigate":
		label, ok := mod.DestinationLabel(item.Destination)
		if !ok {
			return ""
		}
		if link, ok := linkedDestination(item.Destination); ok {
			if link.dashboard {
				label = "dashboard " + link.id
			} else {
				label = "workflow " + link.id
			}
		}
		text := "Remove link to " + label
		if id, remove, matched, err := requestedDestinationEdit(text); err == nil && matched && remove && id == item.Destination {
			return text
		}
	case "metrics":
		id, ok := mod.DashboardTarget(item.Destination)
		if !ok {
			return ""
		}
		const prefix = "Remove live metrics from dashboard "
		// IDs such as before-review need quotes to remain a literal name.
		for _, target := range []string{id, `"` + id + `"`} {
			text := prefix + target
			if name, remove, matched, err := parseMetricReference(text); err == nil && matched && remove && name == id {
				return text
			}
		}
	}
	return ""
}
