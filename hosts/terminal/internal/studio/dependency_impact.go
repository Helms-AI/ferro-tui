package studio

import (
	"fmt"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// A disabled target retains its identity. Only its referring dashboards
// need to be available to the selected provider.
func dependencyTarget(e mod.Entry) (mod.DestinationID, bool) {
	if e.Path == "" || !hasEditableDesign(e) {
		return "", false
	}
	var target mod.DestinationID
	switch e.SchemaVersion {
	case dashboardSchema:
		target = mod.DestinationID("dashboard:" + e.ID)
	case formSchema:
		target = mod.DestinationID("workflow:" + e.ID)
	default:
		return "", false
	}
	if _, ok := linkedDestination(target); !ok {
		return "", false
	}
	return target, true
}

func (w *workspace) dashboardImpact(e mod.Entry) string {
	target, ok := dependencyTarget(e)
	if !ok {
		return ""
	}
	var ids []string
	more := 0
	for _, ref := range w.dashboardsUsing(target) {
		if ref.id == e.ID {
			continue
		}
		if len(ids) < 3 {
			ids = append(ids, ref.id)
		} else {
			more++
		}
	}
	if len(ids) == 0 {
		return ""
	}
	summary := "Available dashboards · " + strings.Join(ids, ", ")
	if more > 0 {
		summary += fmt.Sprintf(" +%d more", more)
	}
	return summary
}
