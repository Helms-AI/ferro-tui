package studio

import (
	"context"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestRepairTaskTableFromChat(t *testing.T) {
	for _, mode := range []string{"normalize", "unknown"} {
		t.Run(mode, func(t *testing.T) {
			last := "dOnE"
			if mode == "unknown" {
				last = "Blocked"
			}
			m, err := mod.Dashboard("Desk", []mod.Component{
				{Kind: "navigate", Value: "tasks.local"},
				{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review API", "IN   progress"}, {"Plan tests", "to  DO"}, {"Ship patch", last}}},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			var calls atomic.Int32
			w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
			w.attachment = "private notes"
			typeText(w, "Edit dashboard Desk: Repair task table")
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.original == nil || b.original.Path != saved.Path || b.stage != builderChat {
				t.Fatal("expected an offline edit of Desk", w.menu, w.notice)
			}
			checkLocal := func() {
				t.Helper()
				if !saved.Current() || w.attachment != "private notes" || calls.Load() != 0 || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
					t.Fatal("edit changed saved state, dispatched work or lost Chat context")
				}
			}

			checkLocal()
			if mode == "unknown" {
				if b.history.Revision() != 1 || !reflect.DeepEqual(b.preview.entry.View, saved.View) {
					t.Fatal("unknown status should prevent even partial repairs")
				}
				if !strings.Contains(strings.ToLower(w.notice), "status") && !strings.Contains(w.notice, "To do") {
					t.Fatal("expected local status guidance", w.notice)
				}
				return
			}
			checkRepair := func(revision uint64) {
				t.Helper()
				checkLocal()
				if b.history.Revision() != revision || b.instruction.text() != "" {
					t.Fatal("expected one local task table repair", b.history.Revision(), b.instruction.text(), w.notice)
				}
				got, err := b.preview.entry.Manifest.DashboardTasks()
				want := []mod.TaskSnapshot{{Title: "Review API", Status: "In progress"}, {Title: "Plan tests", Status: "To do"}, {Title: "Ship patch", Status: "Done"}}
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatal("unexpected repaired task rows", got, err)
				}
			}
			checkRepair(2)
			keyboard(w, tcell.KeyCtrlZ)
			checkLocal()
			if !reflect.DeepEqual(b.preview.entry.View, saved.View) {
				t.Fatal("one undo must restore the original task table")
			}
			keyboard(w, tcell.KeyCtrlY)
			checkRepair(4)
		})
	}
}
