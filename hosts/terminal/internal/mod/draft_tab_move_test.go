package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func orderedTabs() mod.Component {
	return mod.Component{Kind: "tabs", Label: "Release", Children: []mod.Component{
		{Kind: "group", Label: "Check", Shortcut: "c", Children: []mod.Component{{Kind: "button", Action: "check"}}},
		{Kind: "group", Label: "Test", Shortcut: "t", Children: []mod.Component{{Kind: "metric", Binding: "run.test"}, {Kind: "button", Action: "test"}}},
		{Kind: "group", Label: "Build", Shortcut: "b", Children: []mod.Component{{Kind: "button", Action: "build"}, {Kind: "button", Action: "check"}}},
	}}
}

func TestMoveDashboardTab(t *testing.T) {
	for _, tc := range []struct {
		position mod.TabPosition
		title    string
		order    [3]int
	}{
		{mod.TabFirst, " BUILD ", [3]int{2, 0, 1}},
		{mod.TabLast, "check", [3]int{1, 2, 0}},
		{mod.TabLeft, "Test", [3]int{1, 0, 2}},
		{mod.TabRight, "Test", [3]int{0, 2, 1}},
	} {
		t.Run(string(tc.position), func(t *testing.T) {
			root := orderedTabs()
			before := tabDraft(t, "Review", root)
			var d mod.Draft
			if err := d.Push(before); err != nil {
				t.Fatal(err)
			}
			if err := d.MoveDashboardTab(tc.title, tc.position); err != nil {
				t.Fatal(err)
			}
			tabs := root.Children
			root.Children = []mod.Component{tabs[tc.order[0]], tabs[tc.order[1]], tabs[tc.order[2]]}
			want := tabDraft(t, "Review", root)
			if got, _ := d.Current(); d.Revision() != 2 || !reflect.DeepEqual(got, want) {
				t.Fatal("unexpected move or command order")
			}
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
				t.Fatal("lost original or redo")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
				t.Fatal("redo changed the move")
			}
		})
	}
}

func TestMoveDashboardTabGuards(t *testing.T) {
	var empty mod.Draft
	if empty.MoveDashboardTab("Test", mod.TabLast) == nil || empty.Revision() != 0 {
		t.Fatal("missing preview accepted")
	}
	root := orderedTabs()
	ordinary := tabDraft(t, "Review", root)
	mixed := tabDraft(t, "Review", root, mod.Component{Kind: "text", Value: "Ready"})
	root.Children[2].Label = " TEST "
	duplicate := tabDraft(t, "Review", root)
	for _, tc := range []struct {
		name     string
		before   mod.Manifest
		title    string
		position mod.TabPosition
	}{
		{"form", draftForm("Example"), "Test", mod.TabFirst},
		{"mixed", mixed, "Test", mod.TabLast},
		{"nested", tabDraft(t, "Nested", mod.Component{Kind: "group", Children: []mod.Component{orderedTabs()}}), "Test", mod.TabLast},
		{"duplicate", duplicate, "Test", mod.TabFirst},
		{"unknown", ordinary, "private", mod.TabFirst},
		{"blank", ordinary, "  ", mod.TabFirst},
		{"direction", ordinary, "Test", "private"},
		{"first", ordinary, "Check", mod.TabFirst},
		{"left edge", ordinary, "Check", mod.TabLeft},
		{"last", ordinary, "Build", mod.TabLast},
		{"right edge", ordinary, "Build", mod.TabRight},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if d.Push(tc.before) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
				t.Fatal("invalid history")
			}
			if err := d.MoveDashboardTab(tc.title, tc.position); err == nil || strings.Contains(err.Error(), "private") {
				t.Fatal("expected safe refusal", err)
			}
			if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, tc.before) || !d.Redo() {
				t.Fatal("rejection changed history")
			}
		})
	}
}
