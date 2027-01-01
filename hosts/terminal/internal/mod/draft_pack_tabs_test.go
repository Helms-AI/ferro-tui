package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftAddPackTabs(t *testing.T) {
	start := tabDraft(t, "Home", mod.Component{Kind: "text", Value: "Welcome"})
	first := tabDraft(t, "Tests", mod.Component{Kind: "button", Action: "test"})
	last := tabDraft(t, "Build", mod.Component{Kind: "button", Action: "build"})
	sections, err := mod.NewDashboardSections([]mod.Manifest{first, start, last})
	if err != nil {
		t.Fatal(err)
	}
	var d mod.Draft
	if err := d.Push(start); err != nil {
		t.Fatal(err)
	}
	if err := d.Rename("My desk"); err != nil {
		t.Fatal(err)
	}
	before, _ := d.Current()
	want := tabDraft(t, before.Title, mod.Component{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: before.Title, Children: before.View},
		{Kind: "group", Label: first.Title, Children: first.View},
		{Kind: "group", Label: last.Title, Children: last.View},
	}})
	first.View[0].Action = "check"
	if err := d.AddPackTabs(sections, " HOME "); err != nil {
		t.Fatal(err)
	}
	check := func(expected mod.Manifest, revision uint64) {
		t.Helper()
		if current, ok := d.Current(); !ok || !reflect.DeepEqual(current, expected) || d.Revision() != revision {
			t.Fatal("unexpected pack composition at revision", revision)
		}
	}
	check(want, 3)
	if !d.Undo() {
		t.Fatal("missing batch undo")
	}
	check(before, 4)
	if !d.Redo() {
		t.Fatal("missing batch redo")
	}
	check(want, 5)
}

func TestDraftAddPackTabsGuards(t *testing.T) {
	start := tabDraft(t, "Home", mod.Component{Kind: "navigate", Value: "agents.ask"})
	second := tabDraft(t, "Metrics", mod.Component{Kind: "metric", Binding: "run.test"})
	conflict := tabDraft(t, "Questions", mod.Component{Kind: "navigate", Value: "agents.ask"})
	for _, tc := range []struct {
		name, original string
		pack           []mod.Manifest
	}{
		{"no other tabs", "Home", []mod.Manifest{start}},
		{"unknown original", "Other", []mod.Manifest{second, tabDraft(t, "News", mod.Component{Kind: "text", Value: "Latest"})}},
		{"late duplicate link", "Home", []mod.Manifest{start, second, conflict}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sections, err := mod.NewDashboardSections(tc.pack)
			if err != nil {
				t.Fatal(err)
			}
			var d mod.Draft
			if d.Push(start) != nil || d.Rename("Earlier change") != nil || !d.Undo() {
				t.Fatal("missing redo fixture")
			}
			rev := d.Revision()
			if err := d.AddPackTabs(sections, tc.original); err == nil {
				t.Fatal("accepted invalid tab batch")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, start) || d.Revision() != rev || !d.Redo() {
				t.Fatal("failed batch changed draft or lost redo")
			}
			if got, _ := d.Current(); got.Title != "Earlier change" {
				t.Fatal("wrong redo target")
			}
		})
	}
}
