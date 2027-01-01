package mod_test

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTaskMarksScopedHandoff(t *testing.T) {
	board := tabDraft(t, "Board", taskTable([]string{"Done already", "Done"}, []string{"First", "To do"}, []string{"Hidden", "In progress"}, []string{"Last", "In progress"}))
	q := mod.TaskQuery{Scope: mod.TasksOpen, Marked: mod.TaskMarks(0).Toggle(2).Toggle(0)}
	all, err := board.DashboardTasks()
	if err != nil {
		t.Fatal(err)
	}
	result, err := board.QueryTasks(q)
	if err != nil || !slices.Equal(result, []mod.TaskSnapshot{all[1], all[3]}) {
		t.Fatal("expected first and third scoped rows in saved order", result, err)
	}
	want, err := tabDraft(t, "Board", taskTable([]string{"First", "To do"}, []string{"Last", "In progress"})).TaskViewHandoff(mod.TaskQuery{})
	if err != nil {
		t.Fatal(err)
	}
	got, err := board.TaskViewHandoff(q)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("handoff should include only marked rows", err)
	}
}

func TestTaskMarksBoundaries(t *testing.T) {
	var empty mod.TaskMarks
	marks := empty.Toggle(31).Toggle(0)
	if empty.Count() != 0 || marks.Count() != 2 || !marks.Contains(0) || !marks.Contains(31) || marks.Contains(30) || marks.Toggle(31).Toggle(0) != empty {
		t.Fatal("invalid toggle or count", marks)
	}
	for _, i := range []int{-1, 32, 100} {
		if marks.Toggle(i) != marks || marks.Contains(i) {
			t.Fatal("index outside task table", i)
		}
	}
	rows := make([][]string, 32)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("Item %d", i), "To do"}
	}
	board := tabDraft(t, "Board", taskTable(rows...))
	got, err := board.QueryTasks(mod.TaskQuery{Marked: marks})
	if err != nil || len(got) != 2 || got[0].Title != "Item 0" || got[1].Title != "Item 31" {
		t.Fatal("selection at task table boundaries", err, got)
	}
}

func TestTaskMarksGuards(t *testing.T) {
	board := tabDraft(t, "Board", taskTable([]string{"First", "To do"}, []string{"Hidden", "Done"}))
	invalid := tabDraft(t, "Board", taskTable([]string{"First", "To do"}, []string{"Hidden", "Unknown"}))
	first := mod.TaskMarks(0).Toggle(0)
	for _, tc := range []struct {
		board mod.Manifest
		query mod.TaskQuery
	}{
		{board, mod.TaskQuery{Marked: first, Filter: "First"}},
		{board, mod.TaskQuery{Marked: first, Filter: " "}},
		{board, mod.TaskQuery{Marked: first.Toggle(1), Scope: mod.TasksOpen}},
		{board, mod.TaskQuery{Marked: first.Toggle(2)}},
		{board, mod.TaskQuery{Marked: first, Scope: mod.TasksActive}},
		{invalid, mod.TaskQuery{Marked: first, Scope: mod.TasksPending}},
	} {
		if got, err := tc.board.QueryTasks(tc.query); err == nil || got != nil {
			t.Errorf("expected rejection without partial rows for %+v", tc.query)
		}
		if got, err := tc.board.TaskViewHandoff(tc.query); err == nil || !reflect.DeepEqual(got, mod.Manifest{}) {
			t.Errorf("expected rejection without partial handoff for %+v", tc.query)
		}
	}
}
