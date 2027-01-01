package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftReplaceDashboardMetric(t *testing.T) {
	view := dashboardView()
	tabs := view[0].Children
	tabs[0], tabs[1] = tabs[1], tabs[0]
	children := tabs[1].Children
	children[0].Label = "Source files"
	tabs[1].Shortcut = "t"
	before, err := mod.Dashboard("Quality", view)
	if err != nil {
		t.Fatal(err)
	}
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	if err := d.ReplaceDashboardMetric(mod.MetricFiles, mod.MetricTest); err != nil {
		t.Fatal(err)
	}
	children[0] = mod.Component{Kind: "metric", Binding: "run.test"}
	after, err := mod.Dashboard("Quality", view)
	if err != nil {
		t.Fatal(err)
	}
	check := func(want mod.Manifest, revision uint64) {
		t.Helper()
		got, ok := d.Current()
		if !ok || d.Revision() != revision || !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected preview at revision %d: %+v", d.Revision(), got)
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
}

func TestDraftReplaceDashboardMetricFailures(t *testing.T) {
	var empty mod.Draft
	if empty.ReplaceDashboardMetric(mod.MetricFiles, mod.MetricTest) == nil || empty.Revision() != 0 {
		t.Fatal("expected rejection without a dashboard")
	}
	preview := func(view []mod.Component) mod.Manifest {
		t.Helper()
		m, err := mod.Dashboard("Quality", view)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	initial := preview(dashboardView())
	ambiguous := preview(append(dashboardView(), mod.Component{Kind: "metric", Binding: "workspace.files"}))
	duplicate := preview(append(dashboardView(), mod.Component{Kind: "metric", Binding: "run.check"}))
	const unknown = "\x1b[2Jprivate"
	for _, tc := range []struct {
		name     string
		before   mod.Manifest
		from, to mod.MetricID
	}{
		{"form", draftForm("Form"), mod.MetricFiles, mod.MetricCheck},
		{"unknown source", initial, unknown, mod.MetricCheck},
		{"unknown target", initial, mod.MetricFiles, unknown},
		{"missing", initial, mod.MetricTools, mod.MetricCheck},
		{"same", initial, mod.MetricFiles, mod.MetricFiles},
		{"ambiguous", ambiguous, mod.MetricFiles, mod.MetricCheck},
		{"nested destination", duplicate, mod.MetricCheck, mod.MetricFiles},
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
			err := d.ReplaceDashboardMetric(tc.from, tc.to)
			if err == nil || strings.Contains(err.Error(), "private") || strings.ContainsAny(err.Error(), "\x1b\n") || len(err.Error()) > 96 {
				t.Fatalf("unsafe or missing diagnostic %v", err)
			}
			if got, ok := d.Current(); !ok || d.Revision() != 3 || !reflect.DeepEqual(got, tc.before) {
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
