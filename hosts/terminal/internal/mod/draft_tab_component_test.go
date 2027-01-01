package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestAddToDashboardTab(t *testing.T) {
	for _, addition := range []mod.Component{
		{Kind: "metric", Binding: "run.build"},
		{Kind: "button", Action: "test"},
		{Kind: "navigate", Value: "runs.menu"},
		{Kind: "navigate", Value: "workflow:review"},
	} {
		root := orderedTabs()
		root.Children[1].Children = root.Children[1].Children[:1]
		before := tabDraft(t, "Release", root)
		var d mod.Draft
		if err := d.Push(before); err != nil {
			t.Fatal(err)
		}
		if err := d.AddToDashboardTab("  tEsT ", addition); err != nil {
			t.Fatal(err)
		}
		target := &root.Children[1]
		target.Children = append(target.Children, addition)
		want := tabDraft(t, "Release", root)
		if got, _ := d.Current(); d.Revision() != 2 || !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected %s placement or command order", addition.Kind)
		}
		if !d.Undo() {
			t.Fatal("missing undo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
			t.Fatal("lost original or redo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
			t.Fatal("lost new component on redo")
		}
	}
}

func TestAddToDashboardTabGuards(t *testing.T) {
	metric := mod.Component{Kind: "metric", Binding: "git.branch"}
	var empty mod.Draft
	if empty.AddToDashboardTab("Test", metric) == nil || empty.Revision() != 0 {
		t.Fatal("accepted missing draft")
	}
	root := orderedTabs()
	link := mod.Component{Kind: "navigate", Value: "workflow:review"}
	root.Children[2].Children = append(root.Children[2].Children, mod.Component{Kind: "group", Label: "Inner", Children: []mod.Component{link}})
	ordinary := tabDraft(t, "Release", root)
	mixed := tabDraft(t, "Release", root, mod.Component{Kind: "button", Action: "test"})
	root.Children[1].Label = " CHECK "
	ambiguous := tabDraft(t, "Release", root)
	full := orderedTabs()
	for i := 9; i < mod.DashboardCapabilities().MaxComponents; i++ {
		full.Children[0].Children = append(full.Children[0].Children, mod.Component{Kind: "text", Value: "Instructions"})
	}
	for _, tc := range []struct {
		name     string
		before   mod.Manifest
		title    string
		addition mod.Component
	}{
		{"form", draftForm("Form"), "Check", metric},
		{"mixed", mixed, "Check", metric},
		{"nested group", ordinary, "Inner", metric},
		{"ambiguous", ambiguous, "Check", metric},
		{"partial", ordinary, "Che", metric},
		{"missing", ordinary, "private", metric},
		{"empty", ordinary, "", metric},
		{"duplicate metric", ordinary, "Check", mod.Component{Kind: "metric", Binding: "run.test", Label: "Other"}},
		{"duplicate button", ordinary, "Check", mod.Component{Kind: "button", Action: "test"}},
		{"duplicate link", ordinary, "Check", link},
		{"unknown metric", ordinary, "Check", mod.Component{Kind: "metric", Binding: "private"}},
		{"unknown link", ordinary, "Check", mod.Component{Kind: "navigate", Value: "workflow:/private"}},
		{"invalid properties", ordinary, "Check", mod.Component{Kind: "metric", Binding: "git.branch", Action: "test"}},
		{"action", ordinary, "Check", mod.Component{Kind: "button", Action: "exec"}},
		{"text", ordinary, "Check", mod.Component{Kind: "text", Value: "private"}},
		{"group", ordinary, "Check", mod.Component{Kind: "group", Children: []mod.Component{metric}}},
		{"limit", tabDraft(t, "Release", full), "Check", metric},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if d.Push(tc.before) != nil || d.Push(draftForm("Future")) != nil || !d.Undo() {
				t.Fatal("invalid fixture")
			}
			if err := d.AddToDashboardTab(tc.title, tc.addition); err == nil || strings.Contains(err.Error(), "private") {
				t.Fatal("expected safe refusal", err)
			}
			if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, tc.before) || !d.Redo() {
				t.Fatal("failed edit changed history")
			}
		})
	}
}
