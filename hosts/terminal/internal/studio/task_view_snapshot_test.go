package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestTaskViewSource(t *testing.T) {
	m, err := mod.Dashboard("Private board", []mod.Component{
		{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Check API", "In progress"}, {"Publish API", "Done"}, {"Review UI", "To do"}, {"Test API", "To do"}}},
		{Kind: "text", Value: "Private context"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "private-board", "Private board"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.agents = nil
	const active = "Task: Check API\nStatus: In progress"
	const done = "Task: Publish API\nStatus: Done"
	const pending = "Task: Test API\nStatus: To do"
	for _, tc := range []struct {
		scope       mod.TaskScope
		query, want string
	}{
		{"", "aPi", active + "\n\n" + done + "\n\n" + pending},
		{mod.TasksOpen, "ApI", active + "\n\n" + pending},
		{mod.TasksActive, "", active},
		{"", "API iN", active},
		{mod.TasksPending, "ui To", "Task: Review UI\nStatus: To do"},
		{mod.TasksCompleted, "DoNe", done},
	} {
		got, err := w.taskViewSource(e.Name, tc.scope, tc.query)
		if err != nil || !got.taskView || got.id != e.ID || got.path != e.Path || got.digest != e.Digest || got.label != "Selected tasks" || got.scope != tc.scope || got.filter != tc.query || got.body != tc.want {
			t.Errorf("scope %q filter %q: unexpected snapshot %+v, %v", tc.scope, tc.query, got, err)
		}
	}
	reject := func(query string) {
		t.Helper()
		got, err := w.taskViewSource(e.ID, mod.TasksOpen, query)
		if err == nil || got != (questionSnapshot{}) || strings.Contains(err.Error(), "Private") {
			t.Fatalf("unsafe snapshot %+v, %v", got, err)
		}
	}
	reject("Private filter")
	reject("Done")
	dup := e
	dup.ID = "other"
	w.mods.entries = append(w.mods.entries, dup)
	reject("API")
	w.mods.entries = w.mods.entries[:1]
	if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	reject("API")
}
