package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestComposeDashboardTabs(t *testing.T) {
	source := []mod.Manifest{
		tabDraft(t, "Notes", mod.Component{Kind: "text", Value: "Prepare"}),
		tabDraft(t, "Review", mod.Component{Kind: "button", Action: "check"}),
		tabDraft(t, "Plan", mod.Component{Kind: "navigate", Value: "tasks.local"}),
		tabDraft(t, "Report", mod.Component{Kind: "metric", Binding: "run.build"}),
	}
	for count := 2; count <= 4; count++ {
		req := mod.DashboardTabsRequest{Title: "Team desk", Templates: source[:count]}
		history, err := mod.ComposeDashboardTabs(req)
		if err != nil {
			t.Fatal(err)
		}
		var groups []mod.Component
		for _, m := range req.Templates {
			groups = append(groups, mod.Component{Kind: "group", Label: m.Title, Children: m.View})
		}
		want := tabDraft(t, req.Title, mod.Component{Kind: "tabs", Children: groups})
		base := tabDraft(t, req.Title, source[0].View...)
		source[0].View[0].Value = "Changed"
		if got, ok := history.Current(); !ok || !reflect.DeepEqual(got, want) || history.Revision() != 2 || history.UndoDepth() != 1 {
			t.Fatal("missing independent ordered preview", count)
		}
		if !history.Undo() {
			t.Fatal("missing batch undo")
		}
		if got, _ := history.Current(); !reflect.DeepEqual(got, base) || !history.Redo() {
			t.Fatal("missing independent named base or redo")
		}
		source[0].View[0].Value = "Prepare"
	}
}

func TestComposeDashboardTabsGuards(t *testing.T) {
	a := tabDraft(t, "Notes", mod.Component{Kind: "text", Value: "Hello"})
	b := tabDraft(t, "Review", mod.Component{Kind: "button", Action: "check"})
	registered := b
	registered.ID, registered.Name = "review", "Review"
	positioned := b
	positioned.OpenKey = "3"
	invalid := b
	invalid.Commands = nil
	cyclic := b
	cyclic.View = []mod.Component{{Kind: "group"}}
	cyclic.View[0].Children = cyclic.View
	tabs := mod.Component{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: "One", Children: a.View},
		{Kind: "group", Label: "Two", Children: b.View},
	}}
	root := tabDraft(t, "Root", tabs)
	nested := tabDraft(t, "Nested", mod.Component{Kind: "group", Children: []mod.Component{tabs}})
	for _, templates := range [][]mod.Manifest{
		nil, {a}, {a, registered}, {registered, a}, {a, positioned}, {a, invalid}, {a, cyclic}, {a, draftForm("Daily")},
		{root, a}, {a, root}, {a, nested}, {a, a},
	} {
		d, err := mod.ComposeDashboardTabs(mod.DashboardTabsRequest{Title: "Desk", Templates: templates})
		if _, ok := d.Current(); err == nil || ok || d.Revision() != 0 {
			t.Error("expected empty history on invalid input")
		}
	}
}

// The bundled-only route can extend a starter's existing root tab strip.
func TestStarterTabsExtendsBundledBoard(t *testing.T) {
	d, err := mod.StarterTabs(mod.StarterTabsRequest{Title: "Day plan", Templates: []string{"project-board", "git-dashboard"}})
	if err != nil {
		t.Fatal(err)
	}
	m, ok := d.Current()
	if !ok || len(m.View) != 1 || len(m.View[0].Children) != 4 || m.View[0].Children[3].Label != "Git dashboard" {
		t.Fatal("lost bundled board tabs")
	}
}
