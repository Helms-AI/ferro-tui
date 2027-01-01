package mod_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func taskTable(rows ...[]string) mod.Component {
	return mod.Component{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: rows}
}

func TestEditDashboardTask(t *testing.T) {
	root := orderedTabs()
	table := taskTable([]string{"Review", "To do"}, []string{"Existing", "Done"})
	root.Children[2].Children = append(root.Children[2].Children, mod.Component{Kind: "group", Children: []mod.Component{table}})
	var d mod.Draft
	if err := d.Push(tabDraft(t, "Release", root)); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		edit  mod.TaskEdit
		state string
	}{{mod.TaskStart, "In progress"}, {mod.TaskComplete, "Done"}, {mod.TaskReopen, "To do"}} {
		before, _ := d.Current()
		rev := d.Revision()
		if err := d.EditDashboardTask(step.edit, "  REVIEW "); err != nil {
			t.Fatal(err)
		}
		table.Rows[0][1] = step.state
		want := tabDraft(t, "Release", root)
		if got, _ := d.Current(); d.Revision() != rev+1 || !reflect.DeepEqual(got, want) {
			t.Fatal("edit changed content outside selected status", step.edit)
		}
		if !d.Undo() {
			t.Fatal("no undo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
			t.Fatal("lost history")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
			t.Fatal("redo changed content")
		}
	}
}

func TestEditDashboardTaskCreate(t *testing.T) {
	for _, tabs := range []bool{false, true} {
		root := mod.Component{Kind: "text", Value: "Notes"}
		if tabs {
			root = orderedTabs()
		}
		var d mod.Draft
		if err := d.Push(tabDraft(t, "Review", root)); err != nil {
			t.Fatal(err)
		}
		for _, title := range []string{"Run tests", "Build project"} {
			if err := d.EditDashboardTask(mod.TaskAdd, title); err != nil {
				t.Fatal(err)
			}
		}
		table := taskTable([]string{"Run tests", "To do"}, []string{"Build project", "To do"})
		view := []mod.Component{root, table}
		if tabs {
			root.Children[0].Children = append(root.Children[0].Children, table)
			view = []mod.Component{root}
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, tabDraft(t, "Review", view...)) || d.Revision() != 3 {
			t.Fatal("wrong placement or changed commands", tabs)
		}
	}
}

func TestEditDashboardTaskGuards(t *testing.T) {
	var empty mod.Draft
	if empty.EditDashboardTask(mod.TaskAdd, "Task") == nil {
		t.Error("missing draft accepted")
	}
	check := func(before mod.Manifest, edit mod.TaskEdit, title string) {
		t.Helper()
		var d mod.Draft
		if d.Push(before) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
			t.Fatal("invalid history")
		}
		if err := d.EditDashboardTask(edit, title); err == nil || strings.Contains(err.Error(), "private") {
			t.Errorf("expected safe rejection %q %q", edit, title)
		}
		if got, _ := d.Current(); d.Revision() != 3 || !reflect.DeepEqual(got, before) || !d.Redo() {
			t.Fatal("rejected edit changed history")
		}
	}
	table := taskTable([]string{"Release", "To do"})
	normal := tabDraft(t, "Review", table)
	for _, title := range []string{"", " ", "private\n", "private\x1b", strings.Repeat("a", 81), " RELEASE "} {
		check(normal, mod.TaskAdd, title)
	}
	check(normal, mod.TaskStart, "private")
	check(normal, mod.TaskReopen, "Release")
	check(normal, "private", "Release")
	check(draftForm("Form"), mod.TaskAdd, "Review")
	check(tabDraft(t, "Review", orderedTabs()), mod.TaskComplete, "Review")
	check(tabDraft(t, "Review", table, orderedTabs(), table), mod.TaskAdd, "New")
	bad := table
	bad.Columns = []string{"Task", "State"}
	check(tabDraft(t, "Review", bad), mod.TaskAdd, "New")
	for _, row := range [][]string{{"private", "done"}, {" RELEASE ", "Done"}, {" ", "To do"}} {
		bad := taskTable(table.Rows[0], row)
		check(tabDraft(t, "Review", bad), mod.TaskAdd, "New")
	}
	full := taskTable()
	for i := range 32 {
		full.Rows = append(full.Rows, []string{fmt.Sprint(i), "Done"})
	}
	check(tabDraft(t, "Review", full), mod.TaskAdd, "New")
}
