package mod_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestScopedDashboardTasks(t *testing.T) {
	m := tabDraft(t, "Board", taskTable([]string{"First", "In progress"}, []string{"Second", "Done"}, []string{"Third", "To do"}, []string{"Fourth", "In progress"}))
	all, err := m.DashboardTasks()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		scope mod.TaskScope
		label string
		want  []mod.TaskSnapshot
	}{
		{mod.TasksOpen, "Open tasks", []mod.TaskSnapshot{all[0], all[2], all[3]}},
		{mod.TasksActive, "Active tasks", []mod.TaskSnapshot{all[0], all[3]}},
		{mod.TasksPending, "Pending tasks", []mod.TaskSnapshot{all[2]}},
		{mod.TasksCompleted, "Completed tasks", []mod.TaskSnapshot{all[1]}},
	} {
		got, err := m.ScopedDashboardTasks(tc.scope)
		if string(tc.scope) != tc.label || err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("%q got %v %v, want %v", tc.scope, got, err, tc.want)
			continue
		}
		got[0].Title = "Changed"
	}
	open, err := m.OpenDashboardTasks()
	if err != nil || !slices.Equal(open, []mod.TaskSnapshot{all[0], all[2], all[3]}) {
		t.Fatal("open task compatibility or isolation lost", open, err)
	}
}

func TestScopedDashboardTasksGuards(t *testing.T) {
	done := tabDraft(t, "Board", taskTable([]string{"Private", "Done"}))
	pending := tabDraft(t, "Board", taskTable([]string{"Private", "To do"}))
	invalid := tabDraft(t, "Board", taskTable([]string{"Private", "Done"}, []string{"private", "To do"}))
	for _, tc := range []struct {
		board mod.Manifest
		scope mod.TaskScope
	}{
		{done, mod.TasksOpen}, {done, mod.TasksActive}, {done, mod.TasksPending}, {pending, mod.TasksCompleted}, {invalid, mod.TasksCompleted}, {pending, ""}, {pending, "Private"},
	} {
		if got, err := tc.board.ScopedDashboardTasks(tc.scope); got != nil || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("expected safe error for %q got %v %v", tc.scope, got, err)
		}
	}
	if _, err := tabDraft(t, "Board", orderedTabs()).ScopedDashboardTasks(mod.TasksActive); !errors.Is(err, mod.ErrNoTaskTable) {
		t.Fatal("lost absent table error", err)
	}
}
