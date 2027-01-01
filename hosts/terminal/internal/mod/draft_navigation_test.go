package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardDestinationDraft(t *testing.T) {
	view := dashboardView()
	tab := &view[0].Children[1]
	tab.Shortcut = "r"
	tab.Children = append(tab.Children, mod.Component{Kind: "navigate", Value: "mods.paused"})
	before := removalPreview(t, view)
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	if err := d.AddDashboardDestination(mod.DestinationSavedDashboards); err != nil {
		t.Fatal(err)
	}
	added := removalPreview(t, append(view, mod.Component{Kind: "navigate", Value: "dashboards.saved"}))
	check := func(want mod.Manifest, rev uint64) {
		t.Helper()
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) || d.Revision() != rev {
			t.Fatalf("unexpected draft at revision %d: %+v", d.Revision(), got)
		}
	}
	check(added, 2)
	if err := d.RemoveDashboardDestination(mod.DestinationPausedMods); err != nil {
		t.Fatal(err)
	}
	tab.Children = tab.Children[:len(tab.Children)-1]
	removed := removalPreview(t, append(view, mod.Component{Kind: "navigate", Value: "dashboards.saved"}))
	check(removed, 3)
	if !d.Undo() {
		t.Fatal("undo removal")
	}
	check(added, 4)
	if !d.Undo() {
		t.Fatal("undo addition")
	}
	check(before, 5)
	if !d.Redo() || !d.Redo() {
		t.Fatal("redo")
	}
	check(removed, 7)
	if err := d.RemoveDashboardDestination(mod.DestinationSavedDashboards); err != nil {
		t.Fatal(err)
	}
	check(removalPreview(t, view), 8)
}

func TestDashboardDestinationDraftGuards(t *testing.T) {
	link := mod.Component{Kind: "navigate", Value: "mods.paused"}
	nested := dashboardView()
	nested[0].Children[1].Children = []mod.Component{link}
	ordinary := removalPreview(t, dashboardView())
	full := make([]mod.Component, mod.DashboardCapabilities().MaxComponents)
	for i := range full {
		full[i] = mod.Component{Kind: "text", Value: "ready"}
	}
	var d mod.Draft
	if d.AddDashboardDestination(mod.DestinationPausedMods) == nil || d.RemoveDashboardDestination(mod.DestinationPausedMods) == nil || d.Revision() != 0 {
		t.Fatal("edit without a preview")
	}
	for _, tc := range []struct {
		name   string
		before mod.Manifest
		add    bool
		id     mod.DestinationID
	}{
		{"form add", draftForm("Form"), true, "mods.paused"},
		{"form remove", draftForm("Form"), false, "mods.paused"},
		{"unknown add", ordinary, true, "private\x1b"},
		{"unknown remove", ordinary, false, "private\x1b"},
		{"missing", ordinary, false, "mods.paused"},
		{"duplicate nested", removalPreview(t, nested), true, "mods.paused"},
		{"ambiguous nested", removalPreview(t, append(nested, link)), false, "mods.paused"},
		{"empty tab", removalPreview(t, nested), false, "mods.paused"},
		{"empty root", removalPreview(t, []mod.Component{link}), false, "mods.paused"},
		{"full", removalPreview(t, full), true, "mods.paused"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if d.Push(tc.before) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
				t.Fatal("fixture")
			}
			edit := d.RemoveDashboardDestination
			if tc.add {
				edit = d.AddDashboardDestination
			}
			if err := edit(tc.id); err == nil || strings.Contains(err.Error(), "private") || len(err.Error()) > 96 {
				t.Fatalf("expected safe rejection: %v", err)
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, tc.before) || d.Revision() != 3 || !d.Redo() {
				t.Fatal("failed edit changed history")
			}
		})
	}
}
