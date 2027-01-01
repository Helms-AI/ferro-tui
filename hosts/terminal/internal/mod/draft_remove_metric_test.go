package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func removalPreview(t *testing.T, view []mod.Component) mod.Manifest {
	t.Helper()
	m, err := mod.Dashboard("Quality", view)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestDraftRemoveDashboardMetric(t *testing.T) {
	for _, location := range []string{"tab", "root"} {
		t.Run(location, func(t *testing.T) {
			view := dashboardView()
			tabs := view[0].Children
			tabs[0], tabs[1] = tabs[1], tabs[0]
			tabs[1].Shortcut = "t"
			children := tabs[1].Children
			children[0], children[1] = children[1], children[0]
			children[1].Label = "Source files"
			id := mod.MetricFiles
			if location == "root" {
				id = mod.MetricTools
				view = append(view, mod.Component{Kind: "metric", Binding: string(id)})
			}
			before := removalPreview(t, view)
			var d mod.Draft
			if err := d.Push(before); err != nil {
				t.Fatal(err)
			}
			if err := d.RemoveDashboardMetric(id); err != nil {
				t.Fatal(err)
			}
			if location == "tab" {
				tabs[1].Children = []mod.Component{children[0], children[2]}
			} else {
				view = view[:len(view)-1]
			}
			after := removalPreview(t, view)
			check := func(want mod.Manifest, revision uint64) {
				t.Helper()
				got, ok := d.Current()
				if !ok || !reflect.DeepEqual(got, want) || d.Revision() != revision {
					t.Fatalf("wrong preview at revision %d", d.Revision())
				}
			}
			check(after, 2)
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			check(before, 3)
			if !d.Redo() {
				t.Fatal("missing redo")
			}
			check(after, 4)
		})
	}
}

func TestDraftRemoveDashboardMetricFailures(t *testing.T) {
	var empty mod.Draft
	if empty.RemoveDashboardMetric(mod.MetricFiles) == nil || empty.Revision() != 0 {
		t.Error("expected rejection without a dashboard")
	}
	metric := mod.Component{Kind: "metric", Binding: "workspace.files"}
	group := mod.Component{Kind: "group", Label: "Status", Children: []mod.Component{metric}}
	tab := dashboardView()
	tab[0].Children[0] = group
	normal := removalPreview(t, dashboardView())
	for _, tc := range []struct {
		name   string
		before mod.Manifest
		id     mod.MetricID
		reason string
	}{
		{"form", draftForm("Form"), mod.MetricFiles, "dashboard"},
		{"unknown", normal, "\x1b[2Jprivate", "unknown"},
		{"missing", normal, mod.MetricTools, "missing"},
		{"ambiguous", removalPreview(t, append(dashboardView(), metric)), mod.MetricFiles, "multiple"},
		{"empty dashboard", removalPreview(t, []mod.Component{metric}), mod.MetricFiles, "replace"},
		{"empty group", removalPreview(t, []mod.Component{group, {Kind: "text", Value: "Keep"}}), mod.MetricFiles, "replace"},
		{"empty tab", removalPreview(t, tab), mod.MetricFiles, "replace"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			future := draftForm("Later")
			for _, m := range []mod.Manifest{tc.before, future} {
				if err := d.Push(m); err != nil {
					t.Fatal(err)
				}
			}
			if !d.Undo() {
				t.Fatal("undo failed")
			}
			err := d.RemoveDashboardMetric(tc.id)
			if err == nil || !strings.Contains(strings.ToLower(err.Error()), tc.reason) || strings.Contains(err.Error(), "private") || strings.ContainsAny(err.Error(), "\x1b\n") || len(err.Error()) > 96 {
				t.Fatalf("unsafe or missing diagnostic %v", err)
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, tc.before) || d.Revision() != 3 {
				t.Fatal("rejection changed draft")
			}
			if !d.Redo() {
				t.Fatal("rejection lost redo")
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, future) {
				t.Fatal("redo changed")
			}
		})
	}
}
