package studio

import (
	"slices"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Review a validated layout against the last local scan. Report each issue
// once, in pane order, without instantiating panes or inspecting files.
func (w *workspace) layoutWarnings(layout node) []string {
	var warnings []string
	warn := func(issue string) {
		if !slices.Contains(warnings, issue) {
			warnings = append(warnings, issue)
		}
	}
	for _, n := range layout.leaves() {
		if b := w.binding(n); b.active() {
			slot, _ := contribution(n.Pane)
			if b.Disabled {
				warn(slot.Label + " pane · disabled")
			} else if w.boundDashboard(n) == nil && w.boundForm(n) == nil {
				warn(slot.Label + " pane · binding unavailable")
			}
			continue
		}
		switch n.Pane {
		case "mod":
			if !modRef.MatchString(n.Mod) {
				warn("Mod · invalid reference")
			} else if reason := w.layoutModIssue(n.Mod); reason != "" {
				warn("Mod " + n.Mod + " · " + reason)
			}
		case "agent":
			if !slices.ContainsFunc(w.agents, func(p agent.Provider) bool { return p.ID == n.Agent }) {
				warn(agentLabel(n.Agent) + " · not installed")
			}
		case "panel":
			for _, row := range n.Items {
				if label, ok := mod.DashboardActionLabel(mod.DashboardActionID(row.Action)); ok && !w.ready[row.Action] {
					warn(label + " · unavailable")
				}
			}
		}
	}
	return warnings
}

func (w *workspace) layoutModIssue(id string) string {
	index := w.mods.catalogIndex()
	matches := index.byID[id]
	if len(matches) == 0 {
		return "missing"
	}
	e := &w.mods.entries[matches[0]]
	if len(matches) > 1 || index.duplicatePaths[e.Path] {
		return "ambiguous"
	}
	switch e.Availability(w.provider().ID).State {
	case mod.AvailabilityReady:
		return ""
	case mod.AvailabilityDisabled:
		return "disabled"
	case mod.AvailabilityUnbound:
		return "incompatible with selected agent"
	default:
		return "unavailable"
	}
}
