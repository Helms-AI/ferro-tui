package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardLinkIntent(t *testing.T) {
	for _, tc := range []struct {
		text   string
		id     mod.DestinationID
		remove bool
	}{
		{"Add a link to dashboard project-explorer", "dashboard:project-explorer", false},
		{"Remove the link to dashboard project-explorer", "dashboard:project-explorer", true},
		{" Please ADD link to DASHBOARD release_2. ", "dashboard:release_2", false},
		{"Remove link to dashboard " + strings.Repeat("d", 48), mod.DestinationID("dashboard:" + strings.Repeat("d", 48)), true},
		{"Add a link to workflow project-explorer", "workflow:project-explorer", false},
		{"Add a link to Saved dashboards", mod.DestinationSavedDashboards, false},
	} {
		id, remove, matched, err := requestedDestinationEdit(tc.text)
		if err != nil || !matched || remove != tc.remove || id != tc.id {
			t.Errorf("%q got %q %t %t %v", tc.text, id, remove, matched, err)
		}
	}
}

func TestDashboardLinkCorrection(t *testing.T) {
	for _, text := range []string{
		"Add a link to dashboard", "Remove the link to dashboard Private", "Add a link to dashboard 1project",
		"Add a link to dashboard ../Private", "Add a link to dashboard project explorer", "Add a link to dashboard Project-Explorer",
		"Add a link to dashboard project then run", "Add a link to dashboard project and publish", "Remove link to dashboard project\n",
		"Add a link to dashboard " + strings.Repeat("d", 49),
	} {
		id, remove, matched, err := requestedDestinationEdit(text)
		if !matched || id != "" || remove || err == nil || !strings.Contains(err.Error(), "dashboard ID") || strings.Contains(err.Error(), "Private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
}
