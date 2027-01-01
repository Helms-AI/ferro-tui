package mod_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardStarterCatalog(t *testing.T) {
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{
		"project-pulse", "tool-readiness", "quality-checks", "git-dashboard",
		"agent-monitor", "mod-health", "test-monitor", "project-board",
		"project-explorer", "workspace-launcher",
	}
	got, err := mod.DashboardStarters()
	if err != nil || got.Version != 1 || got.DashboardSchema != 2 || len(got.Starters) != len(templates) || len(templates) != len(ids) {
		t.Fatal("missing versioned dashboard starter catalog", err)
	}
	for i, m := range templates {
		want := mod.DashboardStarter{ID: ids[i], Title: m.Title, Prompt: "Preview dashboard template " + m.Title, SuppliesMetrics: len(m.ProjectedMetrics()) > 0}
		if got.Starters[i] != want {
			t.Errorf("starter %d: got %+v, want %+v", i, got.Starters[i], want)
		}
	}
	wire, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var catalog map[string]json.RawMessage
	if err := json.Unmarshal(wire, &catalog); err != nil || len(catalog) != 3 || string(catalog["version"]) != "1" || string(catalog["dashboard_schema"]) != "2" {
		t.Fatal("unexpected catalog JSON", err)
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(catalog["starters"], &rows); err != nil || len(rows) != len(ids) {
		t.Fatal("missing serialized starters", err)
	}
	for i, row := range rows {
		fields := map[string]string{"id": ids[i], "title": templates[i].Title, "prompt": "Preview dashboard template " + templates[i].Title}
		expected := make(map[string]json.RawMessage)
		for key, value := range fields {
			encoded, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			expected[key] = encoded
		}
		expected["supplies_metrics"] = json.RawMessage("false")
		if len(templates[i].ProjectedMetrics()) > 0 {
			expected["supplies_metrics"] = json.RawMessage("true")
		}
		if !reflect.DeepEqual(row, expected) {
			t.Errorf("unexpected serialized descriptor %s", ids[i])
		}
	}
	got.Starters[0] = mod.DashboardStarter{}
	fresh, err := mod.DashboardStarters()
	if err != nil || len(fresh.Starters) != len(ids) || fresh.Starters[0].ID != ids[0] {
		t.Fatal("mutating a starter affected a fresh catalog", err)
	}
}
