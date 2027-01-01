package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardOutline(t *testing.T) {
	view := dashboardView()
	view[0].Label = "Overview"
	view[0].Children[0].Children[0].Label = "private metric"
	view[0].Children[0].Children[1] = mod.Component{Kind: "text", Label: "Instructions", Value: "private prose"}
	view[0].Children[0].Children[2].Label = "private button"
	view[0].Children[1].Children[0].Label = "/Users/private/path"
	view[0].Children[1].Children[1].Label = "Jobs"
	view[0].Children[1].Children[1].Columns[0] = "private column"
	view[0].Children[1].Children[1].Rows[0][0] = "private cell"
	m, err := mod.Dashboard("Private title", view)
	if err != nil {
		t.Fatal(err)
	}
	want := []mod.DashboardPart{
		{Label: "Tabs", Detail: "Overview"},
		{Depth: 1, Label: "Group", Detail: "Status"},
		{Depth: 2, Label: "Ferro files", Detail: "Live metric"},
		{Depth: 2, Label: "Text", Detail: "Instructions"},
		{Depth: 2, Label: "Run tests", Detail: "Action button"},
		{Depth: 1, Label: "Group", Detail: "Report"},
		{Depth: 2, Label: "List"},
		{Depth: 2, Label: "Table", Detail: "Jobs"},
		{Depth: 2, Label: "Check project", Detail: "Action button"},
		{Depth: 2, Label: "Run tests", Detail: "Action button"},
		{Label: "Build project", Detail: "Action button"},
	}
	got, err := mod.DashboardOutline(m)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("wrong structural summary %v %v", got, err)
	}
	got[0].Label = "edited"
	again, err := mod.DashboardOutline(m)
	if err != nil || !reflect.DeepEqual(again, want) || !reflect.DeepEqual(m.View, view) {
		t.Fatal("outline changed the source or retained caller edits")
	}
}

func TestDashboardOutlineCapabilities(t *testing.T) {
	var view []mod.Component
	for _, binding := range mod.DashboardCapabilities().Bindings {
		view = append(view, mod.Component{Kind: "metric", Binding: binding})
	}
	view = append(view, mod.Component{Kind: "text", Label: `C:\private\file`, Value: "private"})
	m, err := mod.Dashboard("Status", view)
	if err != nil {
		t.Fatal(err)
	}
	got, err := mod.DashboardOutline(m)
	if err != nil || len(got) != len(view) {
		t.Fatal("missing capabilities", err)
	}
	for i, want := range []string{"Ferro files", "Tools", "Last check", "Last test", "Last build", "Git branch", "Running agents", "Git operation", "Ready Mods", "Paused Mods", "Disabled Mods", "Agent activity", "Text"} {
		if got[i].Label != want || strings.Contains(got[i].Detail, "private") {
			t.Fatalf("unexpected row %d %v", i, got[i])
		}
	}
}

func TestDashboardOutlineInvalid(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*mod.Manifest)
	}{
		{"form", func(m *mod.Manifest) { *m = draftForm("Form") }},
		{"action", func(m *mod.Manifest) { m.Commands[0].Label = "private" }},
		{"unknown", func(m *mod.Manifest) { m.View[1].Action = "private" }},
		{"cycle", func(m *mod.Manifest) { m.View[0] = mod.Component{Kind: "group", Children: m.View} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := mod.Dashboard("Status", dashboardView())
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(&m)
			if got, err := mod.DashboardOutline(m); err == nil || got != nil || strings.Contains(err.Error(), "private") {
				t.Fatalf("invalid outline %v %v", got, err)
			}
		})
	}
}
