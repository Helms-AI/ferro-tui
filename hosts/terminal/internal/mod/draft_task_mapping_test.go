package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestMapTaskStatus(t *testing.T) {
	board := func(a, b, c string) mod.Manifest {
		root := orderedTabs()
		table := taskTable([]string{"  A ", a}, []string{"B", b}, []string{"C", "Blocked "}, []string{"D", a}, []string{"日本語", c}, []string{"F", "Done"})
		table.Label = " tasks "
		table.Columns = []string{" TASK ", "status"}
		root.Children[2].Children = append(root.Children[2].Children, table)
		return tabDraft(t, "Board", root)
	}
	before := board("Blocked", "blocked", "待機")
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	check := func(want mod.Manifest) {
		t.Helper()
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, want) {
			t.Fatal("changed other dashboard data", got.View)
		}
	}
	apply := func(from, to string, want int) {
		t.Helper()
		if n, err := d.MapTaskStatus(mod.TaskStatusMapping{From: from, To: to}); err != nil || n != want {
			t.Fatal("wrong mapping result", n, err)
		}
	}
	apply("Blocked", "In progress", 2)
	first := board("In progress", "blocked", "待機")
	check(first)
	if d.Revision() != 2 || !d.Undo() {
		t.Fatal("expected one reversible change")
	}
	check(before)
	if !d.Redo() {
		t.Fatal("missing redo")
	}
	check(first)
	apply("blocked", "To do", 1)
	apply("待機", "Done", 1)
	check(board("In progress", "To do", "Done"))
	apply("Blocked ", "Done", 1)
	if err := d.RepairTaskTable(); err != nil {
		t.Fatal("remaining headings should be repairable", err)
	}
	current, _ := d.Current()
	if tasks, err := current.DashboardTasks(); err != nil || len(tasks) != 6 || tasks[2].Status != "Done" {
		t.Fatal("missing mapped tasks", err)
	}
}

func TestMapTaskStatusGuards(t *testing.T) {
	table := taskTable([]string{"Review", "private"})
	wrong := table
	wrong.Columns = []string{"Status", "Task"}
	extra := table
	extra.Columns = []string{"Task", "Status", "Owner"}
	extra.Rows = [][]string{{"Review", "private", "A"}}
	var empty mod.Draft
	if n, err := empty.MapTaskStatus(mod.TaskStatusMapping{From: "private", To: "Done"}); n != 0 || err == nil || empty.Revision() != 0 {
		t.Fatal("empty draft changed")
	}
	reject := func(before mod.Manifest, from, to string) {
		t.Helper()
		var d mod.Draft
		if d.Push(before) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
			t.Fatal("invalid fixture")
		}
		if n, err := d.MapTaskStatus(mod.TaskStatusMapping{From: from, To: to}); n != 0 || err == nil || strings.Contains(err.Error(), "private") {
			t.Fatal("expected safe rejection", n, err)
		}
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, before) || d.Revision() != 3 || !d.Redo() {
			t.Fatal("changed history")
		}
	}
	for _, m := range []mod.Manifest{
		draftForm("Form"), tabDraft(t, "Missing", orderedTabs()), tabDraft(t, "Ambiguous", table, table), tabDraft(t, "Wrong", wrong), tabDraft(t, "Extra", extra),
		tabDraft(t, "Duplicates", taskTable(table.Rows[0], []string{" REVIEW ", "Done"})), tabDraft(t, "Invalid", taskTable(table.Rows[0], []string{" ", "Done"})),
	} {
		reject(m, "private", "Done")
	}
	for _, from := range []string{"", "  ", "To do", "Done", "In progress", " done ", "TO  DO", " in   PROGRESS "} {
		reject(tabDraft(t, "Board", taskTable([]string{"Review", from})), from, "Done")
	}
	m := tabDraft(t, "Board", table)
	for _, from := range []string{"Private", "private ", "private\n", strings.Repeat("x", 161)} {
		reject(m, from, "Done")
	}
	for _, to := range []string{"", "private", "todo", "DONE", "Done ", "unknown"} {
		reject(m, "private", to)
	}
}
