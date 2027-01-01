package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestRepairTaskTable(t *testing.T) {
	board := func(table mod.Component) mod.Manifest {
		root := orderedTabs()
		root.Children[2].Children = append(root.Children[2].Children, table)
		return tabDraft(t, "Board", root)
	}
	before := board(mod.Component{Kind: "table", Label: "  tASKS ", Columns: []string{" TASK ", "status "}, Rows: [][]string{{"  private A ", " TO  DO "}, {"日本語", "in   PROGRESS"}, {"End", "done "}}})
	after := board(taskTable([]string{"  private A ", "To do"}, []string{"日本語", "In progress"}, []string{"End", "Done"}))
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	message, ok := before.TaskTableIssue()
	if !ok || message == "" || strings.Contains(message, "private") {
		t.Fatal("expected safe repair guidance", message)
	}
	if err := d.RepairTaskTable(); err != nil {
		t.Fatal(err)
	}
	check := func(want mod.Manifest) {
		t.Helper()
		got, ok := d.Current()
		if !ok || !reflect.DeepEqual(got, want) {
			t.Fatal("unexpected dashboard", got.View)
		}
	}
	check(after)
	if d.Revision() != 2 || !d.Undo() {
		t.Fatal("expected one edit")
	}
	check(before)
	if !d.Redo() {
		t.Fatal("missing redo")
	}
	check(after)
}

func TestTaskTableIssueGuards(t *testing.T) {
	good := taskTable([]string{"private", "Done"})
	wrong := good
	wrong.Columns = []string{"Status", "Task"}
	dirty := taskTable([]string{"private", "done"})
	dirty.Label = " tasks "
	var empty mod.Draft
	if empty.RepairTaskTable() == nil || empty.Revision() != 0 {
		t.Fatal("edited empty history")
	}
	for _, tc := range []struct {
		name  string
		board mod.Manifest
		issue bool
	}{
		{"missing", tabDraft(t, "Board", orderedTabs()), false},
		{"healthy", tabDraft(t, "Board", good), false},
		{"form", draftForm("Form"), false},
		{"ambiguous", tabDraft(t, "Board", dirty, mod.Component{Kind: "group", Children: []mod.Component{good}}), true},
		{"reversed", tabDraft(t, "Board", wrong), true},
		{"duplicate", tabDraft(t, "Board", taskTable(dirty.Rows[0], []string{" PRIVATE ", "To do"})), true},
		{"empty title", tabDraft(t, "Board", taskTable([]string{" ", "done"})), true},
		{"long title", tabDraft(t, "Board", taskTable([]string{strings.Repeat("a", 81), "done"})), true},
		{"unknown", tabDraft(t, "Board", taskTable(dirty.Rows[0], []string{"Other", "private status"})), true},
		{"alias", tabDraft(t, "Board", taskTable([]string{"Review", "todo"})), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if d.Push(tc.board) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
				t.Fatal("fixture")
			}
			msg, repair := tc.board.TaskTableIssue()
			if repair || (msg != "") != tc.issue || strings.Contains(strings.ToLower(msg), "private") {
				t.Fatal("unexpected diagnosis", msg, repair)
			}
			if tc.name == "unknown" && !strings.Contains(strings.ToLower(msg), "row 2") {
				t.Fatal("missing one-based row", msg)
			}
			if err := d.RepairTaskTable(); err == nil || strings.Contains(strings.ToLower(err.Error()), "private") {
				t.Fatal("unexpected repair result", err)
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, tc.board) || d.Revision() != 3 || !d.Redo() {
				t.Fatal("changed history on rejection")
			}
		})
	}
	malformed := tabDraft(t, "Board", dirty)
	malformed.View[0].Rows[0] = []string{"private"}
	if msg, ok := malformed.TaskTableIssue(); ok || msg == "" || strings.Contains(msg, "private") {
		t.Fatal("invalid row shape accepted", msg)
	}
}
