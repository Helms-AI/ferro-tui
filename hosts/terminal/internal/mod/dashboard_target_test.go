package mod_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardTarget(t *testing.T) {
	for _, id := range []string{"a", "release-review_2", strings.Repeat("a", 48)} {
		dest := mod.DestinationID("dashboard:" + id)
		if target, ok := mod.DashboardTarget(dest); !ok || target != id {
			t.Errorf("missing target %q", id)
		}
		if label, ok := mod.DestinationLabel(dest); !ok || label != "Dashboard · "+id {
			t.Errorf("missing label %q", id)
		}
		if _, ok := mod.WorkflowTarget(dest); ok {
			t.Fatal("dashboard treated as workflow")
		}
	}
	for _, value := range append(mod.DashboardCapabilities().Destinations, "workflow:review") {
		if target, ok := mod.DashboardTarget(mod.DestinationID(value)); ok || target != "" {
			t.Fatal("unrelated destination treated as a dashboard")
		}
	}
}

func TestDashboardTargetGuards(t *testing.T) {
	for _, value := range []string{"dashboard:", "Dashboard:review", "dashboards:review", " dashboard:review", "dashboard:Review", "dashboard:1a", "dashboard:a ", "dashboard:a:b", "dashboard:../private", "dashboard:a.b", "dashboard:á", "dashboard:a\n", "dashboard:a\x1b", "dashboard:" + strings.Repeat("a", 49)} {
		id := mod.DestinationID(value)
		if target, ok := mod.DashboardTarget(id); ok || target != "" {
			t.Fatalf("accepted %q", value)
		}
		if label, ok := mod.DestinationLabel(id); ok || label != "" {
			t.Fatalf("labeled %q", value)
		}
		_, err := mod.Dashboard("Review", []mod.Component{{Kind: "group", Children: []mod.Component{{Kind: "navigate", Value: value}}}})
		if err == nil || !strings.Contains(err.Error(), "view[0].children[0].value") || strings.Contains(err.Error(), "private") {
			t.Fatal("unsafe rejection", err)
		}
	}
	for _, c := range []mod.Component{{Label: "Override"}, {Action: "build"}, {Binding: "run.test"}, {Shortcut: "a"}} {
		c.Kind, c.Value = "navigate", "dashboard:review"
		if _, err := mod.Dashboard("Review", []mod.Component{c}); err == nil {
			t.Fatal("accepted unrelated properties")
		}
	}
}

func TestDashboardTargetDiscovery(t *testing.T) {
	before := mod.DashboardCapabilities().Destinations
	for _, value := range before {
		if strings.HasPrefix(value, "dashboard:") {
			t.Fatal("static dashboard ID advertised")
		}
	}
	a := mod.Manifest{View: []mod.Component{{Kind: "navigate", Value: "workflow:a"}, {Kind: "group", Children: []mod.Component{{Kind: "navigate", Value: "dashboard:z"}}}}}
	b := mod.Manifest{View: []mod.Component{{Kind: "navigate", Value: "dashboard:z"}, {Kind: "navigate", Value: "dashboard:a"}, {Kind: "text", Value: "dashboard:b"}, {Kind: "navigate", Value: "dashboard:../private"}}}
	if got := mod.DashboardDestinations(a, b); !slices.Equal(got, append(slices.Clone(before), "dashboard:a", "dashboard:z", "workflow:a")) {
		t.Fatal("unordered or invalid references", got)
	}
	if !slices.Equal(before, mod.DashboardDestinations()) {
		t.Fatal("local links escaped into public capabilities")
	}
}

func TestDashboardTargetDraft(t *testing.T) {
	root := orderedTabs()
	root.Children[2].Children = append(root.Children[2].Children, mod.Component{Kind: "navigate", Value: "dashboard:review"})
	before := tabDraft(t, "Release", root)
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	if d.AddDashboardDestination("dashboard:review") == nil || d.Revision() != 1 {
		t.Fatal("duplicate link")
	}
	if err := d.ReplaceDashboardDestination("dashboard:review", "dashboard:release"); err != nil {
		t.Fatal(err)
	}
	got, _ := d.Current()
	if !reflect.DeepEqual(got.Commands, before.Commands) || !d.Undo() {
		t.Fatal("changed actions or missing undo")
	}
	if restored, _ := d.Current(); !reflect.DeepEqual(restored, before) {
		t.Fatal("history changed")
	}
}
