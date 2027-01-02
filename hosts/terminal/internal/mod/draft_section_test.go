package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftAddDashboardSection(t *testing.T) {
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		first, section int
		actions        string
	}{
		{0, 1, "test"},
		{1, 0, "test"},
		{0, 2, "test check build"},
	} {
		initial, section := templates[tc.first], templates[tc.section]
		t.Run(initial.Title+"/"+section.Title, func(t *testing.T) {
			var d mod.Draft
			if err := d.Push(initial); err != nil {
				t.Fatal(err)
			}
			if err := d.AddDashboardSection(" " + strings.ToUpper(section.Title) + " "); err != nil {
				t.Fatal(err)
			}
			combined, ok := d.Current()
			if !ok || d.Revision() != 2 || combined.Title != initial.Title || len(combined.View) != len(initial.View)+1 || !reflect.DeepEqual(combined.View[:len(initial.View)], initial.View) {
				t.Fatal("section changed the original layout")
			}
			group := combined.View[len(initial.View)]
			if group.Kind != "group" || group.Label != section.Title || !reflect.DeepEqual(group.Children, section.View) {
				t.Fatal("template was not copied into one named group")
			}
			var actions []string
			for _, cmd := range combined.Commands {
				actions = append(actions, cmd.Action)
			}
			if err := mod.Validate(combined); err != nil || strings.Join(actions, " ") != tc.actions {
				t.Fatal("unexpected action projection", err, actions)
			}
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			if current, _ := d.Current(); !reflect.DeepEqual(current, initial) {
				t.Fatal("undo lost original")
			}
			if !d.Redo() {
				t.Fatal("missing redo")
			}
			if current, _ := d.Current(); !reflect.DeepEqual(current, combined) {
				t.Fatal("redo did not restore section")
			}
			group.Children[0].Children[0].Binding = "private"
			if current, _ := d.Current(); !reflect.DeepEqual(current.View[len(initial.View)].Children, section.View) {
				t.Fatal("mutation escaped snapshot")
			}
		})
	}
}

func TestDraftSectionFailuresPreserveRedo(t *testing.T) {
	var empty mod.Draft
	if empty.AddDashboardSection("Project Pulse") == nil || empty.Revision() != 0 {
		t.Error("accepted section without a draft")
	}
	preview := func(title string, view []mod.Component) mod.Manifest {
		t.Helper()
		m, err := mod.Dashboard(title, view)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	tabs := dashboardView()
	tabs[0].Children[1].Label = " TOOL readiness "
	nested := preview("Daily", tabs)
	full := make([]mod.Component, mod.DashboardCapabilities().MaxComponents-1)
	for i := range full {
		full[i] = mod.Component{Kind: "text", Value: "Ready"}
	}
	large := make([]mod.Component, 6)
	for i := range large {
		large[i] = mod.Component{Kind: "text", Value: strings.Repeat("<", 433)}
	}
	for _, tc := range []struct {
		name          string
		initial       mod.Manifest
		title, reason string
	}{
		{"missing", nested, "", "Unknown"},
		{"unsafe", nested, "\x1b[0mprivate\n" + strings.Repeat("x", 1024), "Unknown"},
		{"ambiguous", nested, "Project Pulse and Quality Checks", "Unknown"},
		{"partial", nested, "Quality", "Unknown"},
		{"self", preview(" project pulse ", dashboardView()), "PROJECT PULSE", "itself"},
		{"nested", nested, "Tool readiness", "already"},
		{"form", draftForm("Report"), "Project Pulse", "dashboard"},
		{"components", preview("Full", full), "Tool Readiness", "64 components"},
		{"size", preview("Large", large), "Quality Checks", "16 KiB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			next := draftForm("Later")
			for _, m := range []mod.Manifest{tc.initial, next} {
				if err := d.Push(m); err != nil {
					t.Fatal(err)
				}
			}
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			err := d.AddDashboardSection(tc.title)
			if err == nil || !strings.Contains(err.Error(), tc.reason) || len(err.Error()) > 96 || strings.Contains(err.Error(), "private") {
				t.Fatalf("missing or unsafe reason: %v", err)
			}
			if current, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(current, tc.initial) {
				t.Fatal("failed composition changed draft")
			}
			if !d.Redo() {
				t.Fatal("lost redo")
			}
			if current, _ := d.Current(); !reflect.DeepEqual(current, next) {
				t.Fatal("redo changed later draft")
			}
		})
	}
}
