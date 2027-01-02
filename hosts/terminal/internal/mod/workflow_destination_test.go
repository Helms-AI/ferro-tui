package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestWorkflowTarget(t *testing.T) {
	for _, id := range []string{"a", "release-review_2", strings.Repeat("a", 48)} {
		dest := mod.DestinationID("workflow:" + id)
		if target, ok := mod.WorkflowTarget(dest); !ok || target != id {
			t.Errorf("missing workflow target %q", id)
		}
		if label, ok := mod.DestinationLabel(dest); !ok || label != "Workflow · "+id {
			t.Errorf("missing workflow label %q", label)
		}
	}
	for _, menu := range mod.DashboardCapabilities().Destinations {
		if target, ok := mod.WorkflowTarget(mod.DestinationID(menu)); ok || target != "" {
			t.Fatal("menu treated as a workflow")
		}
	}
}

func TestWorkflowTargetGuards(t *testing.T) {
	for _, value := range []string{"workflow:", "Workflow:a", "workflows:a", " workflow:a", "workflow:A", "workflow:4a", "workflow:a ", "workflow::a", "workflow:a:b", "workflow:/private", "workflow:../a", "workflow:a.b", "workflow:á", "workflow:a\n", "workflow:a\x1b", "workflow:" + strings.Repeat("a", 49)} {
		dest := mod.DestinationID(value)
		if got, ok := mod.WorkflowTarget(dest); ok || got != "" {
			t.Fatalf("invalid target %q", value)
		}
		if label, ok := mod.DestinationLabel(dest); ok || label != "" {
			t.Fatalf("unexpected label for %q", value)
		}
		_, err := mod.Dashboard("Tools", []mod.Component{{Kind: "group", Children: []mod.Component{{Kind: "navigate", Value: value}}}})
		if err == nil || !strings.Contains(err.Error(), "view[0].children[0].value") || strings.Contains(err.Error(), "private") {
			t.Fatal("expected safe nested rejection", err)
		}
	}
	for _, node := range []mod.Component{{Label: "Custom"}, {Action: "build"}, {Binding: "run.test"}, {Shortcut: "a"}} {
		node.Kind, node.Value = "navigate", "workflow:review"
		if _, err := mod.Dashboard("Tools", []mod.Component{node}); err == nil {
			t.Fatal("unexpected workflow link properties")
		}
	}
}

func TestWorkflowTargetDraft(t *testing.T) {
	view := dashboardView()
	tab := &view[0].Children[1]
	tab.Children = append(tab.Children, mod.Component{Kind: "navigate", Value: "workflow:review"})
	before := removalPreview(t, view)
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	if d.AddDashboardDestination("workflow:review") == nil || d.AddDashboardDestination("workflow:private/path") == nil || d.Revision() != 1 {
		t.Fatal("accepted invalid or duplicate workflow")
	}
	if err := d.AddDashboardDestination("workflow:review-2"); err != nil {
		t.Fatal(err)
	}
	if err := d.RemoveDashboardDestination("workflow:review"); err != nil {
		t.Fatal(err)
	}
	got, _ := d.Current()
	want := removalPreview(t, append(dashboardView(), mod.Component{Kind: "navigate", Value: "workflow:review-2"}))
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(got.Commands, before.Commands) || !d.Undo() || !d.Undo() {
		t.Fatal("workflow link changed commands or other components")
	}
	if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() || !d.Redo() {
		t.Fatal("workflow link history lost")
	}
}

func TestDashboardDestinations(t *testing.T) {
	a := mod.Manifest{View: []mod.Component{{Kind: "navigate", Value: "workflow:z"}, {Kind: "group", Children: []mod.Component{{Kind: "navigate", Value: "workflow:a"}}}}}
	b := mod.Manifest{View: []mod.Component{{Kind: "navigate", Value: "workflow:z"}, {Kind: "text", Value: "workflow:b"}, {Kind: "navigate", Value: "workflow:/private"}, {Kind: "navigate", Value: "workflow:m"}}}
	want := append(mod.DashboardCapabilities().Destinations, "workflow:a", "workflow:m", "workflow:z")
	got := mod.DashboardDestinations(a, b)
	if !reflect.DeepEqual(got, want) {
		t.Fatal("expected stable menu then sorted distinct references", got)
	}
	got[0] = "changed"
	if !reflect.DeepEqual(mod.DashboardDestinations(), mod.DashboardCapabilities().Destinations) {
		t.Fatal("mutated menu catalog")
	}
}
