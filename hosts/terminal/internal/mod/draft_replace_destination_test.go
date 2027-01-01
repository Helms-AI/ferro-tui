package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestReplaceDashboardDestination(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to mod.DestinationID
	}{
		{"repair", "workflow:missing", "workflow:release"},
		{"menu to workflow", mod.DestinationSavedWorkflows, "workflow:release"},
		{"workflow to menu", "workflow:missing", mod.DestinationAgents},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := dashboardView()
			tab := &view[0].Children[1]
			tab.Shortcut = "r"
			tab.Children[1] = mod.Component{Kind: "navigate", Value: string(tc.from)}
			view = append(view, mod.Component{Kind: "text", Value: string(tc.to)})
			before := removalPreview(t, view)
			tab.Children[1].Value = string(tc.to)
			after := removalPreview(t, view)
			var d mod.Draft
			if err := d.Push(before); err != nil {
				t.Fatal(err)
			}
			if err := d.ReplaceDashboardDestination(tc.from, tc.to); err != nil {
				t.Fatal(err)
			}
			if got, _ := d.Current(); d.Revision() != 2 || !reflect.DeepEqual(got, after) {
				t.Fatal("expected one in-place link change")
			}
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
				t.Fatal("lost original layout or redo")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, after) {
				t.Fatal("incorrect redo")
			}
		})
	}
}

func TestReplaceDashboardDestinationGuards(t *testing.T) {
	const source = "workflow:missing"
	const target = "workflow:release"
	var empty mod.Draft
	if empty.ReplaceDashboardDestination(source, target) == nil || empty.Revision() != 0 {
		t.Fatal("accepted missing draft")
	}
	link := mod.Component{Kind: "navigate", Value: source}
	nested := dashboardView()
	nested[0].Children[1].Children = []mod.Component{link}
	single := removalPreview(t, nested)
	duplicate := removalPreview(t, append(nested, link))
	collision := removalPreview(t, append(nested, mod.Component{Kind: "navigate", Value: target}))
	for _, tc := range []struct {
		name     string
		before   mod.Manifest
		from, to mod.DestinationID
	}{
		{"form", draftForm("Review"), source, target},
		{"bad source", single, "workflow:/private", target},
		{"bad target", single, source, "workflow:/private"},
		{"same", single, source, source},
		{"missing", single, mod.DestinationAgents, target},
		{"ambiguous", duplicate, source, target},
		{"nested collision", collision, target, source},
		{"root collision", collision, source, target},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if d.Push(tc.before) != nil || d.Push(draftForm("Future")) != nil || !d.Undo() {
				t.Fatal("bad fixture")
			}
			if err := d.ReplaceDashboardDestination(tc.from, tc.to); err == nil || strings.Contains(err.Error(), "private") {
				t.Fatal("expected safe refusal", err)
			}
			if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, tc.before) || !d.Redo() {
				t.Fatal("rejection changed history")
			}
		})
	}
}
