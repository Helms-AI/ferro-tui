package mod_test

import (
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func taskShortcut(id string) mod.Component {
	return mod.Component{Kind: "navigate", Value: "tasks." + id}
}

func TestAddTaskStatusLinks(t *testing.T) {
	local, open, active, pending, completed := taskShortcut("local"), taskShortcut("open"), taskShortcut("active"), taskShortcut("pending"), taskShortcut("completed")
	table := taskTable([]string{"Review", "Done"})
	text := mod.Component{Kind: "text", Value: "Notes"}
	tabs := func(nodes ...mod.Component) mod.Component {
		root := orderedTabs()
		root.Children[0].Children = []mod.Component{active, table}
		root.Children[2].Children = nodes
		return root
	}
	group := func(nodes ...mod.Component) mod.Component { return mod.Component{Kind: "group", Children: nodes} }
	for _, tc := range []struct {
		name          string
		before, after []mod.Component
	}{
		{"nested link and existing scope", []mod.Component{tabs(text, local, text)}, []mod.Component{tabs(text, local, open, pending, completed, text)}},
		{"nested table", []mod.Component{group(text, table, text)}, []mod.Component{group(text, open, active, pending, completed, table, text)}},
		{"root", []mod.Component{text}, []mod.Component{text, open, active, pending, completed}},
		{"existing repeated scope", []mod.Component{pending, pending}, []mod.Component{pending, pending, open, active, completed}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before, after := tabDraft(t, "Board", tc.before...), tabDraft(t, "Board", tc.after...)
			var d mod.Draft
			if err := d.Push(before); err != nil {
				t.Fatal(err)
			}
			if err := d.AddTaskStatusLinks(); err != nil {
				t.Fatal(err)
			}
			check := func(want mod.Manifest) {
				t.Helper()
				if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) {
					t.Fatalf("unexpected dashboard: %+v", got.View)
				}
			}
			check(after)
			if d.Revision() != 2 || !d.Undo() {
				t.Fatal("expected one undoable change")
			}
			check(before)
			if !d.Redo() {
				t.Fatal("missing redo")
			}
			check(after)
		})
	}
}

func TestAddTaskStatusLinksGuards(t *testing.T) {
	var empty mod.Draft
	if empty.AddTaskStatusLinks() == nil || empty.Revision() != 0 {
		t.Fatal("missing preview accepted")
	}
	local := taskShortcut("local")
	table := taskTable([]string{"Review", "Done"})
	full := make([]mod.Component, mod.DashboardCapabilities().MaxComponents-3)
	for i := range full {
		full[i] = mod.Component{Kind: "text", Value: "Ready"}
	}
	for _, tc := range []struct {
		name   string
		before mod.Manifest
	}{
		{"form", draftForm("Form")},
		{"ambiguous link", tabDraft(t, "Board", local, mod.Component{Kind: "group", Children: []mod.Component{local}})},
		{"ambiguous table", tabDraft(t, "Board", table, table)},
		{"invalid table", tabDraft(t, "Board", taskTable([]string{"Review", "Unknown"}))},
		{"already complete", tabDraft(t, "Board", taskShortcut("open"), taskShortcut("active"), taskShortcut("pending"), taskShortcut("completed"))},
		{"partial capacity", tabDraft(t, "Board", full...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if d.Push(tc.before) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
				t.Fatal("fixture")
			}
			if err := d.AddTaskStatusLinks(); err == nil {
				t.Fatal("expected rejection")
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, tc.before) || d.Revision() != 3 || !d.Redo() {
				t.Fatal("failed edit changed draft history")
			}
		})
	}
}
