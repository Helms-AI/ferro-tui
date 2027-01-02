package mod

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestStarterGuideCatalog(t *testing.T) {
	dashboards, err := DashboardStarters()
	if err != nil {
		t.Fatal(err)
	}
	workflows := WorkflowStarters()
	var want []StarterExample
	for _, d := range dashboards.Starters {
		want = append(want, StarterExample{ID: d.ID, Title: d.Title, Kind: "Dashboard", Prompt: "Create a dashboard called My " + d.Title + " using template " + d.ID, SchemaVersion: dashboards.DashboardSchema})
	}
	for _, f := range workflows.Starters {
		want = append(want, StarterExample{ID: f.ID, Title: f.Title, Kind: "Workflow", Prompt: "Create a workflow called My " + f.Title + " using template " + f.ID, SchemaVersion: workflows.FormSchema})
	}
	guide, err := StarterGuide()
	if err != nil || guide.Version != 1 || !slices.Equal(guide.Starters, want) {
		t.Fatal("expected all dashboard examples then all workflow examples", err)
	}
	raw, err := json.Marshal(guide)
	if err != nil {
		t.Fatal(err)
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil || len(envelope) != 2 || string(envelope["version"]) != "1" {
		t.Fatal("unexpected guide envelope", err)
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(envelope["starters"], &rows); err != nil || len(rows) != len(want) {
		t.Fatal("missing guide rows", err)
	}
	for _, row := range rows {
		if len(row) != 5 || row["id"] == nil || row["title"] == nil || row["kind"] == nil || row["prompt"] == nil || row["schema_version"] == nil {
			t.Fatal("unexpected starter fields", row)
		}
	}
	guide.Starters[0].ID = "changed"
	guide.Starters[len(guide.Starters)-1].Title = "changed"
	fresh, err := StarterGuide()
	if err != nil || !slices.Equal(fresh.Starters, want) {
		t.Fatal("caller mutations changed the guide", err)
	}
}

func TestStarterGuideDuplicateIDs(t *testing.T) {
	dashboards, err := DashboardStarters()
	if err != nil {
		t.Fatal(err)
	}
	workflows := WorkflowStarters()
	workflows.Starters[0].ID = dashboards.Starters[0].ID
	if guide, err := starterGuideFrom(dashboards, workflows); err == nil || len(guide.Starters) != 0 {
		t.Fatal("duplicate ID returned a partial catalog")
	}
}
