package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardTask(t *testing.T) {
	for _, status := range []string{"To do", "In progress", "Done"} {
		root := orderedTabs()
		table := taskTable([]string{"private note", "Done"}, []string{"Review changes", status})
		root.Children[2].Children = append(root.Children[2].Children, table)
		m := tabDraft(t, "Release", root)
		m.ID, m.Name = "release", "Release"
		got, err := m.DashboardTask("  REVIEW changes ")
		if err != nil || got != (mod.TaskSnapshot{Title: "Review changes", Status: status}) {
			t.Fatal("wrong task", got, err)
		}
		if !reflect.DeepEqual(m.View, []mod.Component{root}) {
			t.Fatal("lookup mutated dashboard")
		}
	}
}

func TestDashboardTaskRejects(t *testing.T) {
	table := taskTable([]string{"Review", "To do"})
	normal := tabDraft(t, "Release", table)
	reject := func(m mod.Manifest, title string) {
		t.Helper()
		got, err := m.DashboardTask(title)
		if err == nil || got != (mod.TaskSnapshot{}) || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("expected safe rejection, got %v and %v", got, err)
		}
	}
	for _, name := range []string{"private", "", "  ", "Review\n", strings.Repeat(" ", 80) + "Review"} {
		reject(normal, name)
	}
	reject(draftForm("private"), "Review")
	reject(tabDraft(t, "Release", orderedTabs()), "Review")
	reject(tabDraft(t, "Release", table, mod.Component{Kind: "group", Children: []mod.Component{table}}), "Review")
	bad := table
	bad.Columns = []string{"Task", "private"}
	reject(tabDraft(t, "Release", bad), "Review")
	for _, row := range [][]string{{" REVIEW ", "Done"}, {"private", "done"}, {"private", "private"}, {"  ", "Done"}, {strings.Repeat("a", 81), "Done"}} {
		reject(tabDraft(t, "Release", taskTable(table.Rows[0], row)), "Review")
	}
	normal.View[0].Rows = append(normal.View[0].Rows, []string{"private"})
	reject(normal, "Review")
}
