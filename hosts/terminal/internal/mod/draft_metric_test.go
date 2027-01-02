package mod_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftAddDashboardMetric(t *testing.T) {
	for _, binding := range mod.DashboardCapabilities().Bindings {
		t.Run(binding, func(t *testing.T) {
			view := dashboardView()
			view[0].Children[0].Children[0] = mod.Component{Kind: "text", Value: "New"}
			initial, err := mod.Dashboard("Daily", view)
			if err != nil {
				t.Fatal(err)
			}
			var d mod.Draft
			if err := d.Push(initial); err != nil {
				t.Fatal(err)
			}
			if err := d.AddDashboardMetric(binding); err != nil {
				t.Fatal(err)
			}
			want, err := mod.Dashboard("Daily", append(view, mod.Component{Kind: "metric", Binding: binding}))
			if err != nil {
				t.Fatal(err)
			}
			assertSelected := func(expected mod.Manifest, revision uint64) {
				t.Helper()
				got, ok := d.Current()
				if !ok || d.Revision() != revision || !reflect.DeepEqual(got, expected) {
					t.Fatalf("unexpected draft at revision %d: %+v", d.Revision(), got)
				}
			}
			assertSelected(want, 2)
			if !d.Undo() {
				t.Fatal("missing undo")
			}
			assertSelected(initial, 3)
			if !d.Redo() {
				t.Fatal("missing redo")
			}
			assertSelected(want, 4)
		})
	}
}

func TestDraftMetricFailuresKeepRedo(t *testing.T) {
	var empty mod.Draft
	if empty.AddDashboardMetric("run.test") == nil || empty.Revision() != 0 || empty.Redo() || empty.Undo() {
		t.Error("empty draft changed")
	}
	preview := func(view []mod.Component) mod.Manifest {
		t.Helper()
		m, err := mod.Dashboard("Preview", view)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	tabs := dashboardView()
	// The preexisting metric lives in the inactive tab.
	tabs[0].Children[0], tabs[0].Children[1] = tabs[0].Children[1], tabs[0].Children[0]
	nested := preview(tabs)
	full := make([]mod.Component, mod.DashboardCapabilities().MaxComponents)
	for i := range full {
		full[i] = mod.Component{Kind: "text", Value: "Line"}
	}
	// Each < encodes as six bytes in JSON. Fill the last few hundred
	// bytes with plain text so adding one metric crosses the catalog limit.
	large := make([]mod.Component, 6)
	for i := range large {
		large[i] = mod.Component{Kind: "text", Value: strings.Repeat("<", 430)}
	}
	big := preview(large)
	raw, err := json.MarshalIndent(big, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	remaining := (16 << 10) - len(raw) - 1
	for i := range big.View {
		count := min(512-len(big.View[i].Value), remaining)
		big.View[i].Value += strings.Repeat("x", count)
		remaining -= count
	}
	if remaining != 0 {
		t.Fatal("size limit fixture too small")
	}
	tests := []struct {
		name            string
		before          mod.Manifest
		binding, reason string
	}{
		{"nested duplicate", nested, "workspace.files", "already"},
		{"top-level duplicate", preview([]mod.Component{{Kind: "metric", Binding: "run.check"}}), "run.check", "already"},
		{"private", nested, "\x1b[2Jprivate" + strings.Repeat("?", 8192), "Unknown"},
		{"form", draftForm("Greeting"), "tools.ready", "dashboard"},
		{"component limit", preview(full), "run.test", "64 components"},
		{"size limit", big, "run.test", "16 KiB"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			after := draftForm("Later")
			for _, m := range []mod.Manifest{tc.before, after} {
				if err := d.Push(m); err != nil {
					t.Fatal(err)
				}
			}
			if !d.Undo() {
				t.Fatal("undo failed")
			}
			err := d.AddDashboardMetric(tc.binding)
			if err == nil || !strings.Contains(err.Error(), tc.reason) || len(err.Error()) > 96 ||
				strings.ContainsAny(err.Error(), "\x1b\n") || strings.Contains(err.Error(), "private") {
				t.Fatalf("unsafe or missing diagnostic %v", err)
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, tc.before) || d.Revision() != 3 {
				t.Fatal("failed edit changed the draft")
			}
			if !d.Redo() {
				t.Fatal("failed edit discarded redo")
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, after) {
				t.Fatal("redo restored the wrong draft")
			}
		})
	}
}

func TestCyclicMetricLookup(t *testing.T) {
	view := []mod.Component{{Kind: "group"}}
	view[0].Children = view
	if mod.HasDashboardMetric(view, "run.test") {
		t.Fatal("cyclic group matched metric")
	}
	if mod.HasDashboardMetric(view, "") {
		t.Fatal("empty binding matched group")
	}
}
