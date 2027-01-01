package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func arrangePreview(t *testing.T, view []mod.Component) mod.Manifest {
	t.Helper()
	m, err := mod.Dashboard("Status", view)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestDraftArrangeDashboardMetrics(t *testing.T) {
	build := mod.Component{Kind: "metric", Binding: "run.build", Label: "Yesterday"}
	test := mod.Component{Kind: "metric", Binding: "run.test"}
	button := mod.Component{Kind: "button", Action: "test"}
	note := mod.Component{Kind: "text", Value: "Done"}
	pair := []mod.Component{build, test}
	horizontal := mod.Component{Kind: "group", Value: "horizontal", Children: pair}
	vertical := mod.Component{Kind: "group", Value: "vertical", Children: pair}
	tabs := func(direction string) mod.Component {
		return mod.Component{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "Notes", Shortcut: "n", Children: []mod.Component{note}},
			{Kind: "group", Label: "Tests", Tone: "accent", Shortcut: "t", Value: direction, Children: pair},
		}}
	}
	mixed := func(children ...mod.Component) mod.Component {
		return mod.Component{Kind: "group", Label: "Summary", Value: "horizontal", Children: children}
	}
	for _, tc := range []struct {
		name          string
		across        bool
		before, after []mod.Component
	}{
		{"root", true, pair, []mod.Component{horizontal}},
		{"distinct runs", true, []mod.Component{build, test, button, build, test, note, test}, []mod.Component{horizontal, button, horizontal, note, test}},
		{"nested tab", true, []mod.Component{tabs(""), note}, []mod.Component{tabs("horizontal"), note}},
		{"stack all", false, []mod.Component{horizontal, tabs("horizontal"), button}, []mod.Component{vertical, tabs("vertical"), button}},
		{"mixed horizontal", false, []mod.Component{mixed(button, build, test, note)}, []mod.Component{mixed(button, vertical, note)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := arrangePreview(t, tc.before), arrangePreview(t, tc.after)
			var d mod.Draft
			if err := d.Push(before); err != nil {
				t.Fatal(err)
			}
			if err := d.ArrangeDashboardMetrics(tc.across); err != nil {
				t.Fatal(err)
			}
			assert := func(want mod.Manifest, revision uint64) {
				t.Helper()
				if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) || d.Revision() != revision {
					t.Fatalf("wrong layout at revision %d: %+v", d.Revision(), got.View)
				}
			}
			assert(after, 2)
			if d.ArrangeDashboardMetrics(tc.across) == nil {
				t.Fatal("repeated edit accepted")
			}
			assert(after, 2)
			if !d.Undo() {
				t.Fatal("no undo")
			}
			assert(before, 3)
			if !d.Redo() {
				t.Fatal("no redo")
			}
			assert(after, 4)
		})
	}
}

func TestDraftArrangeFailuresPreserveRedo(t *testing.T) {
	var empty mod.Draft
	if empty.ArrangeDashboardMetrics(true) == nil || empty.Revision() != 0 {
		t.Error("empty draft changed")
	}
	metric := mod.Component{Kind: "metric", Binding: "run.test"}
	other := mod.Component{Kind: "metric", Binding: "run.build"}
	barrier := mod.Component{Kind: "button", Action: "test"}
	deep := []mod.Component{metric, other, barrier}
	c := mod.DashboardCapabilities()
	for range c.MaxDepth - 1 {
		deep = []mod.Component{{Kind: "group", Children: deep}}
	}
	full := make([]mod.Component, c.MaxComponents)
	for i := range full {
		full[i] = metric
	}
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		before mod.Manifest
		across bool
		reason string
	}{
		{"form", draftForm("Form"), true, "dashboard"},
		{"isolated", arrangePreview(t, []mod.Component{metric, barrier, other}), true, "two metrics"},
		{"templates with actions", templates[2], false, "two metrics"},
		{"already horizontal", templates[0], true, "already"},
		{"implicit vertical", arrangePreview(t, []mod.Component{metric, other}), false, "already"},
		{"depth", arrangePreview(t, deep), true, "levels"},
		{"count", arrangePreview(t, full), true, "components"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			next := draftForm("Future")
			for _, m := range []mod.Manifest{tc.before, next} {
				if err := d.Push(m); err != nil {
					t.Fatal(err)
				}
			}
			if !d.Undo() {
				t.Fatal("undo failed")
			}
			if err := d.ArrangeDashboardMetrics(tc.across); err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("missing guidance: %v", err)
			}
			if current, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(current, tc.before) {
				t.Fatal("failed reflow changed history")
			}
			if !d.Redo() {
				t.Fatal("lost redo")
			}
			if current, _ := d.Current(); !reflect.DeepEqual(current, next) {
				t.Fatal("changed future revision")
			}
		})
	}
}
