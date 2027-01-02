package studio

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestOutlineContextButtons(t *testing.T) {
	w := fixture(t)
	check := func(id mod.DashboardActionID, want string) {
		t.Helper()
		item := mod.DashboardItem{Kind: "button", Action: id, DashboardPart: mod.DashboardPart{Label: "private", Detail: "/private/path"}}
		if got := w.outlineContext(item); got != want {
			t.Errorf("public context %q, want %q", got, want)
		}
	}
	for _, ready := range []bool{true, false} {
		w.ready["test"], w.ready["check"], w.ready["build"] = ready, ready, ready
		check("test", "Button · Run tests · Approval required")
		check("build", "Button · Build project · Approval required")
		check("check", "Button · Check project · Runs on selection")
		w.busy = "private operation"
	}
	w.commands = slices.Clone(w.commands)
	for i := range w.commands {
		if w.commands[i].ID == "check" {
			w.commands[i].Label = "private"
			w.commands[i].Risk = "write"
			check("check", "Button · Check project · Approval required")
			w.commands[i].Risk = "private"
			check("check", "")
		}
	}
	check("private", "")
	if w.confirm != nil || len(w.runs.latest) > 0 {
		t.Fatal("ran a dashboard action")
	}
}

func TestOutlineContextPublicOnly(t *testing.T) {
	w := fixture(t)
	w.branchName = "private-branch"
	w.draft.set("private draft")
	check := func(item mod.DashboardItem, want string) {
		t.Helper()
		item.Label, item.Detail = "private", "/private/file"
		if got := w.outlineContext(item); got != want {
			t.Errorf("%s context %q, want %q", item.Kind, got, want)
		}
	}
	caps := mod.DashboardCapabilities()
	for _, value := range caps.Bindings {
		id := mod.MetricID(value)
		metric, _ := mod.LookupMetric(id)
		check(mod.DashboardItem{Kind: "metric", Binding: id}, "Metric · "+metric.Discovery+" · "+outlineMetrics[id])
	}
	for _, value := range caps.Destinations {
		id := mod.DestinationID(value)
		label, _ := mod.DestinationLabel(id)
		check(mod.DashboardItem{Kind: "navigate", Destination: id}, "Link · "+label+" · "+outlineDestinations[id])
	}
	for _, id := range []string{"private", "other"} {
		dest := mod.DestinationID("dashboard:" + id)
		check(mod.DashboardItem{Kind: "navigate", Destination: dest}, "Link · Opens a saved dashboard")
		check(mod.DashboardItem{Kind: "navigate", Destination: mod.DestinationID("workflow:" + id)}, "Link · Opens a saved workflow")
		check(mod.DashboardItem{Kind: "metrics", Destination: dest}, "Shared metrics · Shows metrics from another dashboard")
	}
	for kind, want := range map[string]string{"text": "Text · Shows a saved message", "list": "List · Shows a saved list of items", "table": "Table · Shows saved rows and columns", "tabs": "Tabs · Shows one group at a time", "group": "Group · Arranges related items together"} {
		check(mod.DashboardItem{Kind: kind}, want)
	}
	for _, item := range []mod.DashboardItem{{Kind: "private"}, {Kind: "metric", Binding: "private"}, {Kind: "navigate", Destination: "dashboard:private/path"}, {Kind: "metrics", Destination: "workflow:private"}} {
		check(item, "")
	}
	if w.draft.text() != "private draft" || w.confirm != nil || w.menu != "" {
		t.Fatal("changed local state")
	}
}
