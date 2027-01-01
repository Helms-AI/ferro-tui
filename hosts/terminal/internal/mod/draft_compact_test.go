package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestCompactDashboardMetrics(t *testing.T) {
	branch := mod.Component{Kind: "metric", Binding: "git.branch", Label: "Current branch"}
	check := mod.Component{Kind: "metric", Binding: "run.check"}
	test := mod.Component{Kind: "metric", Binding: "run.test"}
	build := mod.Component{Kind: "metric", Binding: "run.build"}
	files := mod.Component{Kind: "metric", Binding: "workspace.files"}
	button := mod.Component{Kind: "button", Action: "test"}
	note := mod.Component{Kind: "text", Value: "Build"}
	row := func(nodes ...mod.Component) mod.Component {
		return mod.Component{Kind: "group", Value: "horizontal", Children: nodes}
	}
	tab := func(direction string, nodes ...mod.Component) mod.Component {
		return mod.Component{Kind: "tabs", Children: []mod.Component{{Kind: "group", Label: "Checks", Shortcut: "c", Tone: "accent", Value: direction, Children: nodes}}}
	}
	mixed := row(button, check, test, build)
	for _, tc := range []struct {
		name          string
		before, after []mod.Component
	}{
		{"odd run", []mod.Component{branch, check, test, build, files}, []mod.Component{row(branch, check), row(test, build), files}},
		{"barriers", []mod.Component{branch, button, check, test, note, build, files, mixed}, []mod.Component{branch, button, row(check, test), note, row(build, files), mixed}},
		{"tab pair", []mod.Component{tab("vertical", check, test)}, []mod.Component{tab("horizontal", check, test)}},
		{"wide tab", []mod.Component{tab("horizontal", branch, check, test, build, files)}, []mod.Component{tab("vertical", row(branch, check), row(test, build), files)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			before, after := arrangePreview(t, tc.before), arrangePreview(t, tc.after)
			if err := d.Push(before); err != nil {
				t.Fatal(err)
			}
			if err := d.CompactDashboardMetrics(); err != nil {
				t.Fatal(err)
			}
			assert := func(want mod.Manifest, rev uint64) {
				t.Helper()
				if m, ok := d.Current(); !ok || d.Revision() != rev || !reflect.DeepEqual(m, want) {
					t.Fatalf("unexpected revision %d: %+v", d.Revision(), m.View)
				}
			}
			assert(after, 2)
			if d.CompactDashboardMetrics() == nil {
				t.Fatal("repeat edit accepted")
			}
			assert(after, 2)
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			assert(before, 3)
			if !d.Redo() {
				t.Fatal("missing redo")
			}
			assert(after, 4)
		})
	}
}

func TestCompactDashboardMetricsFailureKeepsRedo(t *testing.T) {
	var empty mod.Draft
	if empty.CompactDashboardMetrics() == nil || empty.Revision() != 0 {
		t.Fatal("empty draft changed")
	}
	metric := mod.Component{Kind: "metric", Binding: "run.test"}
	button := mod.Component{Kind: "button", Action: "check"}
	caps := mod.DashboardCapabilities()
	deep := []mod.Component{metric, metric, button}
	for range caps.MaxDepth - 1 {
		deep = []mod.Component{{Kind: "group", Children: deep}}
	}
	full := make([]mod.Component, caps.MaxComponents)
	for i := range full {
		full[i] = metric
	}
	mixed := mod.Component{Kind: "group", Value: "horizontal", Children: []mod.Component{metric, metric, button}}
	for name, original := range map[string]mod.Manifest{
		"form":     draftForm("Form"),
		"isolated": arrangePreview(t, []mod.Component{metric, button, metric}),
		"mixed":    arrangePreview(t, []mod.Component{mixed}),
		"depth":    arrangePreview(t, deep),
		"count":    arrangePreview(t, full),
	} {
		t.Run(name, func(t *testing.T) {
			var d mod.Draft
			future := draftForm("Future")
			for _, m := range []mod.Manifest{original, future} {
				if err := d.Push(m); err != nil {
					t.Fatal(err)
				}
			}
			if !d.Undo() || d.CompactDashboardMetrics() == nil {
				t.Fatal("expected refusal")
			}
			if m, _ := d.Current(); !reflect.DeepEqual(m, original) || d.Revision() != 3 {
				t.Fatal("changed preview")
			}
			if !d.Redo() {
				t.Fatal("lost redo")
			}
			if m, _ := d.Current(); !reflect.DeepEqual(m, future) {
				t.Fatal("changed redo")
			}
		})
	}
}
