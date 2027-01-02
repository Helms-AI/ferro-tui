package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestOutlineHintButtons(t *testing.T) {
	w := fixture(t)
	for _, tc := range []struct {
		action mod.DashboardActionID
		policy string
	}{
		{"check", "Runs on selection"}, {"test", "Approval required"}, {"build", "Approval required"},
	} {
		item := mod.DashboardItem{Kind: "button", Action: tc.action}
		for _, ready := range []bool{false, true} {
			w.ready[string(tc.action)] = ready
			state := "Unavailable"
			if ready {
				state = "Ready"
			}
			if got := w.outlineHint("owner", item); got != state+" · "+tc.policy {
				t.Errorf("%s: %q", tc.action, got)
			}
		}
	}
	if w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 {
		t.Fatal("hint ran a button")
	}
	w.busy = "private task"
	if got := w.outlineHint("owner", mod.DashboardItem{Kind: "button", Action: "test"}); !strings.Contains(got, "Busy") || strings.Contains(got, "private") {
		t.Fatal(got)
	}
}

func TestOutlineHintSources(t *testing.T) {
	w := sharedMetricHealthFixture(t)
	for _, tc := range []struct {
		kind string
		dest mod.DestinationID
		want string
	}{
		{"navigate", "dashboard:empty", "Open dashboard · Ready"},
		{"navigate", "workflow:absent", "Open workflow · Missing"},
		{"metrics", "dashboard:empty", "Shared metrics · No metrics"},
		{"metrics", "dashboard:pulse", "Shared metrics · Ready"},
		{"metrics", "dashboard:mixed", "Shared metrics · Self reference"},
		{"navigate", mod.DestinationSearchTables, "Search this dashboard’s tables"},
	} {
		if got := w.outlineHint("mixed", mod.DashboardItem{Kind: tc.kind, Destination: tc.dest}); got != tc.want {
			t.Errorf("%s %s: %q", tc.kind, tc.dest, got)
		}
	}
	w.mods.entries[2].Disabled = true
	if got := w.outlineHint("mixed", mod.DashboardItem{Kind: "metrics", Destination: "dashboard:pulse"}); got != "Shared metrics · Disabled" {
		t.Fatal(got)
	}
	if w.menu != "" || w.confirm != nil || w.busy != "" {
		t.Fatal("hint opened a destination")
	}
}

func TestOutlineHintLocalDescriptions(t *testing.T) {
	w := fixture(t)
	w.branchName = "private-branch"
	check := func(item mod.DashboardItem) {
		item.Label, item.Detail = "private-label", "private-detail"
		if got := w.outlineHint("owner", item); got == "" || strings.Contains(got, "private") || strings.Contains(got, "Unavailable") {
			t.Errorf("missing or unsafe hint for %s %s %s: %q", item.Kind, item.Binding, item.Destination, got)
		}
	}
	c := mod.DashboardCapabilities()
	for _, binding := range c.Bindings {
		check(mod.DashboardItem{Kind: "metric", Binding: mod.MetricID(binding)})
	}
	for _, dest := range c.Destinations {
		check(mod.DashboardItem{Kind: "navigate", Destination: mod.DestinationID(dest)})
	}
	for _, kind := range []string{"text", "list", "table", "group", "tabs"} {
		check(mod.DashboardItem{Kind: kind})
	}
}
