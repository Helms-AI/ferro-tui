package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSavedTaskCountsScreen(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cols   int
		table  bool
		labels [2]string
	}{
		{"wide", 42, true, [2]string{"↵ Show open tasks · 2", "↵ Show active tasks · 0"}},
		{"compact", 17, true, [2]string{"↵ Open tasks", "↵ Active tasks"}},
		{"no task table", 42, false, [2]string{"↵ Show open tasks", "↵ Show active tasks"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := []mod.Component{{Kind: "navigate", Value: "tasks.open"}, {Kind: "navigate", Value: "tasks.active"}}
			if tc.table {
				view = append(view, mod.Component{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Plan tests", "To do"}, {"Review API", "To do"}}})
			}
			m, err := mod.Dashboard("Desk", view)
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			var d dashboardView
			text := dashboardScreen(t, &d, w, &saved, tc.cols, 10, false)
			for i, want := range tc.labels {
				if len(d.cells) <= i || d.cells[i].text != want || d.cells[i].action != view[i].Value || !strings.Contains(text, want) {
					t.Errorf("expected visible %q for %s, got\n%s", want, view[i].Value, text)
				}
			}
		})
	}
}

func TestTaskCountsTrackSavedRevision(t *testing.T) {
	w := fixture(t)
	var d dashboardView
	for _, tc := range []struct{ digest, status, count string }{{"one", "To do", "1"}, {"two", "Done", "0"}} {
		m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "tasks.open"}, {Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Ship", tc.status}}}})
		if err != nil {
			t.Fatal(err)
		}
		m.ID, m.Name = "desk", "Desk"
		e := mod.Entry{Manifest: m, Digest: tc.digest}
		got := dashboardScreen(t, &d, w, &e, 44, 10, false)
		if !strings.Contains(got, "↵ Show open tasks · "+tc.count) {
			t.Error(got)
		}
		got = dashboardScreen(t, &d, w, &e, 44, 10, true)
		if !strings.Contains(got, "Show open tasks · Preview") || strings.Contains(got, "tasks · "+tc.count) {
			t.Error(got)
		}
	}
}
