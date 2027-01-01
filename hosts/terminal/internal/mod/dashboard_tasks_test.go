package mod_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDashboardTasks(t *testing.T) {
	root := orderedTabs()
	root.Children[2].Children = append(root.Children[2].Children, taskTable([]string{"Write tests", "Done"}, []string{"Add 日本語", "In progress"}, []string{"Build", "To do"}))
	m := tabDraft(t, "Release", root)
	want := []mod.TaskSnapshot{{Title: "Write tests", Status: "Done"}, {Title: "Add 日本語", Status: "In progress"}, {Title: "Build", Status: "To do"}}
	got, err := m.DashboardTasks()
	if err != nil || !slices.Equal(got, want) {
		t.Fatal("lost saved order or statuses", got, err)
	}
	got[0].Title = "Changed"
	got[1].Status = "Done"
	again, err := m.DashboardTasks()
	if err != nil || !slices.Equal(again, want) {
		t.Fatal("task snapshots shared mutable data", again, err)
	}
}

func TestDashboardTasksRejects(t *testing.T) {
	reject := func(m mod.Manifest) {
		t.Helper()
		got, err := m.DashboardTasks()
		if err == nil || got != nil || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("expected safe error without partial result, got %v, %v", got, err)
		}
	}
	table := taskTable([]string{"Private note", "To do"})
	reject(draftForm("Private"))
	reject(tabDraft(t, "Private", orderedTabs()))
	reject(tabDraft(t, "Private", table, mod.Component{Kind: "group", Children: []mod.Component{table}}))
	for _, row := range [][]string{{" PRIVATE NOTE ", "Done"}, {"Other", "done"}, {"Other", "Private"}, {" ", "Done"}, {strings.Repeat("x", 81), "Done"}} {
		reject(tabDraft(t, "Private", taskTable(table.Rows[0], row)))
	}
	wrong := table
	wrong.Columns = []string{"Task", "Private"}
	reject(tabDraft(t, "Private", wrong))
	m := tabDraft(t, "Private", table)
	m.View[0].Rows = append(m.View[0].Rows, []string{"Private"})
	reject(m)
}

func TestDashboardTasksMissingTable(t *testing.T) {
	empty := tabDraft(t, "Release", orderedTabs())
	if rows, err := empty.DashboardTasks(); rows != nil || !errors.Is(err, mod.ErrNoTaskTable) || err.Error() != "Add a task first" {
		t.Fatalf("expected missing table sentinel and original guidance, got %v, %v", rows, err)
	}
	table := taskTable([]string{"Review", "Done"})
	for _, invalid := range []mod.Manifest{
		draftForm("Greeting"),
		tabDraft(t, "Ambiguous", table, table),
		tabDraft(t, "Invalid", taskTable([]string{"Review", "Unknown"})),
	} {
		if rows, err := invalid.DashboardTasks(); rows != nil || err == nil || errors.Is(err, mod.ErrNoTaskTable) {
			t.Fatalf("invalid board treated as empty: %v, %v", rows, err)
		}
	}
}
