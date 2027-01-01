package mod_test

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTaskCounts(t *testing.T) {
	root := orderedTabs()
	root.Children[2].Children = []mod.Component{taskTable([]string{"A", "In progress"}, []string{"B", "To do"}, []string{"C", "In progress"}, []string{"D", "Done"}, []string{"E", "Done"}, []string{"F", "Done"})}
	m := tabDraft(t, "Release", root)
	counts := m.TaskCounts()
	m.View[0].Children[2].Children[0].Rows[1][1] = "Done"
	for scope, want := range map[mod.TaskScope]int{"": 6, mod.TasksOpen: 3, mod.TasksActive: 2, mod.TasksPending: 1, mod.TasksCompleted: 3} {
		if got, ok := counts.Count(scope); !ok || got != want {
			t.Errorf("%q got %d, %t, want %d", scope, got, ok, want)
		}
	}
	if got, ok := counts.Count("Unknown"); ok || got != 0 {
		t.Error("unknown scope returned count", got)
	}
	if got, ok := m.TaskCounts().Count(mod.TasksPending); !ok || got != 0 {
		t.Error("new revision missing zero pending count", got, ok)
	}
	done := tabDraft(t, "Done", taskTable([]string{"A", "Done"})).TaskCounts()
	for _, scope := range []mod.TaskScope{mod.TasksOpen, mod.TasksActive, mod.TasksPending} {
		if got, ok := done.Count(scope); !ok || got != 0 {
			t.Error("expected explicit zero", scope, got, ok)
		}
	}
}

func TestTaskCountsUnavailable(t *testing.T) {
	table := taskTable([]string{"Review", "Done"})
	malformed := tabDraft(t, "Malformed", table)
	malformed.View[0].Rows = nil
	for _, m := range []mod.Manifest{
		draftForm("Form"),
		tabDraft(t, "Missing", orderedTabs()),
		tabDraft(t, "Ambiguous", table, table),
		tabDraft(t, "Invalid", taskTable(table.Rows[0], []string{"A", "Unknown"})),
		tabDraft(t, "Duplicate", taskTable(table.Rows[0], []string{"review", "Done"})),
		malformed,
	} {
		counts := m.TaskCounts()
		for _, scope := range []mod.TaskScope{"", mod.TasksOpen, mod.TasksActive, mod.TasksPending, mod.TasksCompleted} {
			if got, ok := counts.Count(scope); ok || got != 0 {
				t.Errorf("%q unexpected count for %q: %d, %t", m.Name, scope, got, ok)
			}
		}
	}
}
