package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRequestedDestinationEdit(t *testing.T) {
	for _, tc := range []struct {
		text   string
		want   mod.DestinationID
		remove bool
	}{
		{"Add a link to Paused Mods", mod.DestinationPausedMods, false},
		{"Add link to Saved dashboards", mod.DestinationSavedDashboards, false},
		{"Add a link to Saved workflows", mod.DestinationSavedWorkflows, false},
		{"Remove the link to Saved workflows", mod.DestinationSavedWorkflows, true},
		{"Add a link to Agents", mod.DestinationAgents, false},
		{"Add a link to Project tasks", "tasks.local", false},
		{"Remove the link to Project tasks", "tasks.local", true},
		{"Add a link to Search tables", "tables.local", false},
		{"Remove the link to Search tables", "tables.local", true},
		{"Add a link to Project files", "project.files", false},
		{"Remove the link to Project files", "project.files", true},
		{"Remove the link to Paused Mods", mod.DestinationPausedMods, true},
		{" Please remove link to SAVED DASHBOARDS. ", mod.DestinationSavedDashboards, true},
	} {
		id, remove, matched, err := requestedDestinationEdit(tc.text)
		if !matched || err != nil || id != tc.want || remove != tc.remove {
			t.Errorf("%q got %q remove=%t matched=%t err=%v", tc.text, id, remove, matched, err)
		}
	}
}

func TestRequestedDestinationCorrection(t *testing.T) {
	for _, text := range []string{"Add a link", "Remove the link to", "Add a link to /private/file", "Add link to https://private", "Add link to Paused Mods and run tests", "Remove link to Saved dashboards then save", "Add a link to Paused\nMods"} {
		id, _, matched, err := requestedDestinationEdit(text)
		if id != "" || !matched || err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("missing local correction for %q", text)
			continue
		}
		for _, value := range mod.DashboardCapabilities().Destinations {
			label, ok := mod.DestinationLabel(mod.DestinationID(value))
			if !ok || !strings.Contains(err.Error(), label) {
				t.Errorf("expected supported destination %q in %q", value, err)
			}
		}
	}
}

func TestRequestedDestinationLeavesMetricsAlone(t *testing.T) {
	for _, text := range []string{"Add paused Mods", "Add mods.paused", "Remove mods.paused", "Remove the Paused Mods metric", "Add Paused Mods as a section", "How can I add a link to Paused Mods?", "Add linked metrics", "Remove the link color from the title"} {
		if id, _, matched, err := requestedDestinationEdit(text); matched || id != "" || err != nil {
			t.Errorf("unexpected match for %q", text)
		}
	}
}
