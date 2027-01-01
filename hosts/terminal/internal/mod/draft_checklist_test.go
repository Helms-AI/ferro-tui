package mod_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestAddChecklist(t *testing.T) {
	for _, existing := range []bool{false, true} {
		root := orderedTabs()
		var rows [][]string
		target := &root.Children[0]
		if existing {
			target = &root.Children[2]
			rows = [][]string{{"Existing", "In progress"}, {"Shipped", "Done"}}
			target.Children = append(target.Children, taskTable(rows...))
		}
		before := tabDraft(t, "Review", root)
		var d mod.Draft
		if err := d.Push(before); err != nil {
			t.Fatal(err)
		}
		tasks := []mod.TaskSnapshot{{Title: "Build", Status: "Done"}, {Title: "Review", Status: "To do"}, {Title: "Test", Status: "In progress"}}
		if err := d.AddChecklist(tasks); err != nil {
			t.Fatal(err)
		}
		tasks[0].Title = "changed"
		tasks[1].Status = "Done"
		rows = append(rows, []string{"Build", "Done"}, []string{"Review", "To do"}, []string{"Test", "In progress"})
		if existing {
			target.Children[len(target.Children)-1] = taskTable(rows...)
		} else {
			target.Children = append(target.Children, taskTable(rows...))
		}
		want := tabDraft(t, "Review", root)
		if got, _ := d.Current(); d.Revision() != 2 || !reflect.DeepEqual(got, want) {
			t.Fatal("lost tasks, actions or tab structure")
		}
		if !d.Undo() {
			t.Fatal("missing undo")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, before) || !d.Redo() {
			t.Fatal("one undo did not restore original")
		}
		if got, _ := d.Current(); !reflect.DeepEqual(got, want) {
			t.Fatal("redo changed checklist")
		}
	}
}

func TestAddChecklistRejects(t *testing.T) {
	valid := mod.TaskSnapshot{Title: "Review", Status: "Done"}
	var empty mod.Draft
	if empty.AddChecklist([]mod.TaskSnapshot{valid}) == nil {
		t.Error("empty draft accepted")
	}
	check := func(m mod.Manifest, tasks ...mod.TaskSnapshot) {
		t.Helper()
		var d mod.Draft
		if d.Push(m) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
			t.Fatal("invalid history")
		}
		err := d.AddChecklist(tasks)
		got, _ := d.Current()
		if err == nil || strings.Contains(err.Error(), "private") || d.Revision() != 3 || !reflect.DeepEqual(got, m) || !d.Redo() {
			t.Errorf("unsafe rejection or partial edit: %v", err)
		}
	}
	table := taskTable([]string{"Existing", "In progress"})
	board := tabDraft(t, "Review", table)
	check(board)
	for _, bad := range []mod.TaskSnapshot{
		{Title: " EXISTING ", Status: "To do"}, {Title: " review ", Status: "Done"}, {Title: "private", Status: "done"}, {Title: "private\n", Status: "To do"}, {Title: " ", Status: "Done"},
	} {
		check(board, valid, bad)
	}
	check(draftForm("Form"), valid)
	check(tabDraft(t, "Review", table, table), valid)
	check(tabDraft(t, "Review", taskTable([]string{"private", "Unknown"})), valid)
	full := make([]mod.TaskSnapshot, 32)
	for i := range full {
		full[i] = mod.TaskSnapshot{Title: fmt.Sprint(i), Status: "Done"}
	}
	check(board, full...)
	var d mod.Draft
	if d.Push(board) != nil || d.AddChecklist(full[:31]) != nil {
		t.Fatal("32 combined tasks should fit")
	}
	for i := range full {
		full[i].Title = fmt.Sprintf("%02d", i) + strings.Repeat("<", 78)
	}
	check(tabDraft(t, "Review", orderedTabs()), full...)
}
