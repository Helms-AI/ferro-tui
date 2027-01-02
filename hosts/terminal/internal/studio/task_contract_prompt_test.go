package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTaskRulesFollowAdvertisedLinks(t *testing.T) {
	caps := mod.DashboardCapabilities()
	full := dashboardDesignInstructions(caps)
	for _, fragment := range []string{`"label":"Tasks","columns":["Task","Status"]`, "tasks.local = To do, In progress, Done", "tasks.open = To do, In progress", "tasks.active = In progress", "tasks.pending = To do", "tasks.completed = Done", "distinct task titles", "Do not invent tasks"} {
		if !strings.Contains(full, fragment) {
			t.Errorf("missing %q", fragment)
		}
	}
	caps.Destinations = []string{"tasks.pending", "runs.menu"}
	partial := dashboardDesignInstructions(caps)
	if strings.Contains(partial, "tasks.active") || !strings.Contains(partial, "tasks.pending = To do") {
		t.Error("guidance disagrees with enabled destinations")
	}
	caps.Destinations = []string{"runs.menu"}
	if strings.Contains(dashboardDesignInstructions(caps), `"label":"Tasks"`) {
		t.Error("task instructions without any supported task links")
	}
}
