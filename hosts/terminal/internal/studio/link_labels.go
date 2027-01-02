package studio

import (
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// A live link describes what pressing Enter does. A review names the surface
// it opens, so opening an editor never sounds like dispatching a request.
type linkLabels struct{ action, preview, surface string }

func dashboardLinkLabels(id mod.DestinationID, label string, scope mod.TaskScope) linkLabels {
	if theme, ok := mod.ThemeTarget(id); ok {
		return linkLabels{label, theme.Name, "Theme picker · " + theme.Name}
	}
	switch id {
	case mod.DestinationThemes:
		return linkLabels{label, "Theme picker", "Theme picker"}
	case mod.DestinationAskAgents:
		return linkLabels{label, label, "Agent question editor"}
	case mod.DestinationSearchTables:
		return linkLabels{label, label, "Table search"}
	}
	action := "Open " + label
	if scope != "" {
		action = "Show " + strings.ToLower(label)
	}
	return linkLabels{action, action, label}
}
