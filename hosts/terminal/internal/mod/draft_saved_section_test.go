package mod_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func savedSectionSource(t *testing.T) mod.Manifest {
	t.Helper()
	m, err := mod.Dashboard("Health", dashboardView())
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu, m.After = "private-id", "Private name", "Private menu", "Private neighbor"
	return m
}

func TestDraftAddSavedSection(t *testing.T) {
	source := savedSectionSource(t)
	initial, err := mod.Dashboard("Daily", []mod.Component{{Kind: "button", Action: "check"}})
	if err != nil {
		t.Fatal(err)
	}
	var d mod.Draft
	if err := d.Push(initial); err != nil {
		t.Fatal(err)
	}
	if err := d.AddSavedSection(source); err != nil {
		t.Fatal(err)
	}
	result, ok := d.Current()
	if !ok || d.Revision() != 2 || len(result.View) != 2 || result.Title != "Daily" || !reflect.DeepEqual(result.View[0], initial.View[0]) {
		t.Fatal("composition lost current draft")
	}
	section := result.View[1]
	if section.Kind != "group" || section.Label != "Health" || !reflect.DeepEqual(section.Children, source.View) {
		t.Fatal("expected a named snapshot of the dashboard view")
	}
	if err := mod.Validate(result); err != nil || len(result.Commands) != 3 || result.Commands[0].Action != "check" || result.Commands[1].Action != "test" || result.Commands[2].Action != "build" {
		t.Fatal("unexpected derived commands", result.Commands, err)
	}
	raw, err := json.Marshal(result)
	if err != nil || strings.Contains(strings.ToLower(string(raw)), "private") {
		t.Fatal("registration leaked into section", err)
	}
	source.View[0].Children[1].Children[1].Rows[0][0] = "changed"
	source.Commands[0].Action = "exec"
	if !d.Undo() {
		t.Fatal("missing undo")
	}
	if current, _ := d.Current(); !reflect.DeepEqual(current, initial) {
		t.Fatal("undo changed original")
	}
	if !d.Redo() {
		t.Fatal("missing redo")
	}
	if current, _ := d.Current(); !reflect.DeepEqual(current, result) || result.View[1].Children[0].Children[1].Children[1].Rows[0][0] != "one" {
		t.Fatal("source mutation escaped into a snapshot")
	}
	if err := d.AddSavedSection(savedSectionSource(t)); err == nil || d.Revision() != 4 {
		t.Fatal("accepted duplicate saved section")
	}
}

func TestDraftSavedSectionFailures(t *testing.T) {
	var empty mod.Draft
	if empty.AddSavedSection(savedSectionSource(t)) == nil || empty.Revision() != 0 {
		t.Error("accepted section without preview")
	}
	if err := empty.Push(draftForm("Form")); err != nil {
		t.Fatal(err)
	}
	if empty.AddSavedSection(savedSectionSource(t)) == nil || empty.Revision() != 1 {
		t.Error("accepted section into a form")
	}
	view := []mod.Component{{Kind: "text", Value: "Ready"}}
	for range mod.DashboardCapabilities().MaxDepth - 1 {
		view = []mod.Component{{Kind: "group", Children: view}}
	}
	deep, err := mod.Dashboard("Nested", view)
	if err != nil {
		t.Fatal(err)
	}
	current, err := mod.Dashboard("Current", dashboardView())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		edit func(*mod.Manifest)
	}{
		{"self", func(m *mod.Manifest) { m.Title = " CURRENT " }},
		{"nested duplicate", func(m *mod.Manifest) { m.Title = " report " }},
		{"executable", func(m *mod.Manifest) { m.Commands[0].Program = "private"; m.Commands[0].Action = "exec" }},
		{"tampered button", func(m *mod.Manifest) { m.Commands[0].Action = "build" }},
		{"form", func(m *mod.Manifest) { *m = draftForm("Form") }},
		{"invalid identity", func(m *mod.Manifest) { m.ID = "/private" }},
		{"overdeep", func(m *mod.Manifest) { *m = deep }},
		{"cycle", func(m *mod.Manifest) { m.View = []mod.Component{{Kind: "group"}}; m.View[0].Children = m.View }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			after := draftForm("After")
			for _, m := range []mod.Manifest{current, after} {
				if err := d.Push(m); err != nil {
					t.Fatal(err)
				}
			}
			if !d.Undo() {
				t.Fatal("undo missing")
			}
			source := savedSectionSource(t)
			tc.edit(&source)
			if err := d.AddSavedSection(source); err == nil || strings.Contains(strings.ToLower(err.Error()), "private") {
				t.Fatalf("unsafe or missing error: %v", err)
			}
			if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, current) {
				t.Fatal("failed edit mutated draft")
			}
			if !d.Redo() {
				t.Fatal("failed edit removed redo")
			}
			if got, _ := d.Current(); !reflect.DeepEqual(got, after) {
				t.Fatal("lost redo snapshot")
			}
		})
	}
}
