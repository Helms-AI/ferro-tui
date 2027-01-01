package mod_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestQueryTasks(t *testing.T) {
	m := tabDraft(t, "Board", taskTable([]string{"Review API", "In progress"}, []string{"Review UI", "Done"}, []string{"Réviser", "To do"}, []string{"Review docs", "To do"}))
	all, err := m.DashboardTasks()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		scope  mod.TaskScope
		filter string
		want   []mod.TaskSnapshot
	}{
		{"", "", all},
		{"", "rEvIeW", []mod.TaskSnapshot{all[0], all[1], all[3]}},
		{"", "RÉVI", all[2:3]},
		{mod.TasksOpen, "Review", []mod.TaskSnapshot{all[0], all[3]}},
		{mod.TasksPending, "TO DO", all[2:]},
		{mod.TasksActive, "api IN", all[:1]},
		{mod.TasksCompleted, " Done", all[1:2]},
		{mod.TasksPending, "API", nil},
		{"", " review", nil},
	} {
		got, err := m.QueryTasks(mod.TaskQuery{Scope: tc.scope, Filter: tc.filter})
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("scope %q filter %q got %v %v", tc.scope, tc.filter, got, err)
		}
		if len(got) > 0 {
			got[0].Title = "Changed"
		}
	}
	done := tabDraft(t, "Board", taskTable([]string{"Review", "Done"}))
	if got, err := done.QueryTasks(mod.TaskQuery{Scope: mod.TasksOpen}); err != nil || len(got) != 0 {
		t.Fatal("empty scope result", got, err)
	}
}

func TestTaskViewHandoff(t *testing.T) {
	board := tabDraft(t, "Board", taskTable([]string{"Review API", "In progress"}, []string{"Review private", "Done"}, []string{"private {owner}", "To do"}, []string{"Review UI", "To do"}))
	form, err := board.TaskViewHandoff(mod.TaskQuery{Scope: mod.TasksOpen, Filter: "REVIEW"})
	if err != nil {
		t.Fatal(err)
	}
	selected := tabDraft(t, "Board", taskTable([]string{"Review API", "In progress"}, []string{"Review UI", "To do"}))
	expected, err := selected.TaskHandoff(mod.TasksOpen)
	if err != nil {
		t.Fatal(err)
	}
	expected.Template = strings.Replace(expected.Template, "## Open tasks", "## Selected tasks", 1)
	if !reflect.DeepEqual(form, expected) {
		t.Fatal("unexpected view snapshot", form.Template)
	}
	if all, err := selected.TaskViewHandoff(mod.TaskQuery{}); err != nil || !reflect.DeepEqual(all, expected) {
		t.Fatal("all tasks handoff", err)
	}
	for _, q := range []mod.TaskQuery{{Filter: "missing"}, {Filter: "{owner}"}, {Scope: "unknown"}} {
		if got, err := board.TaskViewHandoff(q); err == nil || !reflect.DeepEqual(got, mod.Manifest{}) {
			t.Fatal("expected rejection without partial handoff", q)
		}
	}
}

func TestQueryTasksGuards(t *testing.T) {
	table := taskTable([]string{"Review", "Done"})
	for _, tc := range []struct {
		m     mod.Manifest
		scope mod.TaskScope
	}{
		{tabDraft(t, "Missing", orderedTabs()), ""},
		{tabDraft(t, "Ambiguous", table, table), mod.TasksCompleted},
		{tabDraft(t, "Invalid", taskTable(table.Rows[0], []string{"Hidden", "Unknown"})), mod.TasksCompleted},
		{tabDraft(t, "Board", table), "Unknown"},
	} {
		if got, err := tc.m.QueryTasks(mod.TaskQuery{Scope: tc.scope, Filter: "Review"}); err == nil || got != nil {
			t.Fatal("expected invalid query or board rejection", got)
		}
	}
}
