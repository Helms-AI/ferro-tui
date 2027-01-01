package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardActionLabels(t *testing.T) {
	for _, id := range mod.DashboardCapabilities().Actions {
		label, ok := mod.DashboardActionLabel(mod.DashboardActionID(id))
		m, err := mod.Dashboard("Action", []mod.Component{{Kind: "button", Action: id}})
		if err != nil || !ok || label == "" || len(m.Commands) != 1 || m.Commands[0].Label != label {
			t.Fatalf("command mismatch for %s", id)
		}
	}
	for _, id := range []mod.DashboardActionID{"", "exec", "render", "Build", "test\n", "mods.paused"} {
		if label, ok := mod.DashboardActionLabel(id); ok || label != "" {
			t.Fatalf("accepted %q", id)
		}
	}
}

func TestDraftDashboardButtonHistory(t *testing.T) {
	initial := removalPreview(t, []mod.Component{{Kind: "metric", Binding: "run.test"}, {Kind: "navigate", Value: "mods.paused"}})
	var d mod.Draft
	if err := d.Push(initial); err != nil {
		t.Fatal(err)
	}
	check := func(revision uint64, want mod.Manifest) {
		t.Helper()
		got, ok := d.Current()
		if !ok || d.Revision() != revision || !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected revision %d: %+v", d.Revision(), got)
		}
	}
	if err := d.AddDashboardButton("test"); err != nil {
		t.Fatal(err)
	}
	withTest := removalPreview(t, append(initial.View, mod.Component{Kind: "button", Action: "test"}))
	check(2, withTest)
	if err := d.AddDashboardButton("check"); err != nil {
		t.Fatal(err)
	}
	both := removalPreview(t, append(withTest.View, mod.Component{Kind: "button", Action: "check"}))
	check(3, both)
	if err := d.RemoveDashboardButton("test"); err != nil {
		t.Fatal(err)
	}
	withCheck := removalPreview(t, append(initial.View, mod.Component{Kind: "button", Action: "check"}))
	check(4, withCheck)
	if err := d.RemoveDashboardButton("check"); err != nil {
		t.Fatal(err)
	}
	check(5, initial)
	if !d.Undo() {
		t.Fatal("undo failed")
	}
	check(6, withCheck)
	if !d.Redo() {
		t.Fatal("redo failed")
	}
	check(7, initial)
}

func TestDraftDashboardButtonNested(t *testing.T) {
	view := dashboardView()
	tab := &view[0].Children[1]
	tab.Shortcut = "s"
	tab.Children[2].Label = "Custom"
	var d mod.Draft
	if err := d.Push(removalPreview(t, view)); err != nil {
		t.Fatal(err)
	}
	if err := d.RemoveDashboardButton("check"); err != nil {
		t.Fatal(err)
	}
	tab.Children = append(tab.Children[:2], tab.Children[3])
	want := removalPreview(t, view)
	if got, _ := d.Current(); !reflect.DeepEqual(got, want) || len(got.Commands) != 2 || got.Commands[0].ID != "test" || got.Commands[1].ID != "build" {
		t.Fatal("changed nested siblings or lost command order")
	}
}

func TestDraftDashboardButtonGuards(t *testing.T) {
	var empty mod.Draft
	if empty.AddDashboardButton("test") == nil || empty.RemoveDashboardButton("test") == nil || empty.Revision() != 0 {
		t.Fatal("missing preview accepted")
	}
	build := mod.Component{Kind: "button", Action: "build"}
	only := removalPreview(t, []mod.Component{build})
	nested := removalPreview(t, dashboardView())
	full := make([]mod.Component, mod.DashboardCapabilities().MaxComponents)
	for i := range full {
		full[i] = mod.Component{Kind: "text", Value: "ready"}
	}
	for _, tc := range []struct {
		name string
		m    mod.Manifest
		add  bool
		id   mod.DashboardActionID
	}{
		{"form add", draftForm("Form"), true, "test"},
		{"form remove", draftForm("Form"), false, "build"},
		{"unknown", only, true, "private\x1b"},
		{"execution", only, true, "exec"},
		{"render", only, true, "render"},
		{"missing", only, false, "test"},
		{"nested duplicate", nested, true, "check"},
		{"ambiguous", nested, false, "test"},
		{"empty root", only, false, "build"},
		{"empty group", removalPreview(t, []mod.Component{{Kind: "group", Children: []mod.Component{build}}, {Kind: "text", Value: "More"}}), false, "build"},
		{"full", removalPreview(t, full), true, "build"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if d.Push(tc.m) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
				t.Fatal("fixture")
			}
			edit := d.RemoveDashboardButton
			if tc.add {
				edit = d.AddDashboardButton
			}
			if err := edit(tc.id); err == nil || strings.Contains(err.Error(), "private") || len(err.Error()) > 96 {
				t.Fatalf("expected safe rejection: %v", err)
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, tc.m) || d.Revision() != 3 || !d.Redo() {
				t.Fatal("failed edit changed history")
			}
		})
	}
}
