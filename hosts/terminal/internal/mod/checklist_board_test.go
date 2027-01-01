package mod_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestProjectBoardWithTasks(t *testing.T) {
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	var want mod.Manifest
	for _, m := range templates {
		if m.Title == "Project board" {
			want = m
			break
		}
	}
	if want.Title == "" {
		t.Fatal("missing bundled Project board")
	}
	want.Title = "Release plan"
	work := &want.View[0].Children[0]
	work.Children = append(work.Children, taskTable([]string{"Review API", "In progress"}, []string{"Run tests", "To do"}, []string{"日本語", "Done"}))
	tasks := []mod.TaskSnapshot{{Title: "Review API", Status: "In progress"}, {Title: "Run tests", Status: "To do"}, {Title: "日本語", Status: "Done"}}
	got, err := mod.ProjectBoardWithTasks(want.Title, tasks)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("changed board structure, actions or tasks", err)
	}
	rows, err := got.DashboardTasks()
	if err != nil || !reflect.DeepEqual(rows, tasks) {
		t.Fatal("wrong task order or status", err)
	}
	tasks[0].Title = "Changed"
	if !reflect.DeepEqual(got, want) {
		t.Fatal("retained caller data")
	}
	tasks[0].Title = "Review API"
	got.View[0].Children[0].Children[0].Binding = "changed"
	got.Commands[0].Action = "changed"
	again, err := mod.ProjectBoardWithTasks(want.Title, tasks)
	if err != nil || !reflect.DeepEqual(again, want) {
		t.Fatal("shared mutated template", err)
	}
}

func TestProjectBoardWithTasksGuards(t *testing.T) {
	valid := mod.TaskSnapshot{Title: "Review", Status: "To do"}
	reject := func(title string, tasks ...mod.TaskSnapshot) {
		t.Helper()
		got, err := mod.ProjectBoardWithTasks(title, tasks)
		if err == nil || !reflect.DeepEqual(got, mod.Manifest{}) || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("invalid checklist returned data or unsafe error: %v", err)
		}
	}
	reject("Review")
	reject("private\n", valid)
	reject("", valid)
	for _, bad := range []mod.TaskSnapshot{
		{Title: " REVIEW ", Status: "Done"}, {Title: " ", Status: "Done"}, {Title: "private\n", Status: "Done"}, {Title: strings.Repeat("x", 81), Status: "To do"}, {Title: "private", Status: "done"}, {Title: "private", Status: "In progress "}, {Title: "private"},
	} {
		reject("Plan", valid, bad)
	}
	full := make([]mod.TaskSnapshot, 32)
	for i := range full {
		full[i] = mod.TaskSnapshot{Title: fmt.Sprintf("Task %d", i), Status: "Done"}
	}
	if _, err := mod.ProjectBoardWithTasks("Review", full); err != nil {
		t.Fatal("32 valid tasks rejected", err)
	}
	reject("Plan", append(full, valid)...)
	for i := range full {
		full[i].Title = fmt.Sprintf("%02d", i) + strings.Repeat("<", 78)
	}
	reject("Plan", full...)
}
