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

func TestTaskStatusMappingFromChat(t *testing.T) {
	const mapping = `Map task status "Blocked" to "To do"`
	for _, tc := range []struct{ name, instruction string }{
		{"map", mapping},
		{"invalid", `Map task status "Blocked" to "Waiting"`},
		{"compound", mapping + " then run tests"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := mod.Dashboard("Desk", []mod.Component{
				{Kind: "navigate", Value: "tasks.local"},
				{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review API", "Blocked"}, {"Plan tests", "blocked"}, {"Ship patch", "Done"}, {"Check docs", "Blocked"}}},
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
			typeText(w, "Edit dashboard Desk: "+tc.instruction)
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
			if tc.name != "map" {
				if b.history.Revision() != 1 || !reflect.DeepEqual(b.preview.entry.View, saved.View) || b.instruction.text() != tc.instruction || w.notice == "" || strings.Contains(w.notice, w.attachment) {
					t.Fatal("invalid mapping must remain a local correction", w.notice)
				}
				if !strings.Contains(strings.ToLower(w.notice), "status") && !strings.Contains(w.notice, "To do") {
					t.Fatal("missing local mapping guidance", w.notice)
				}
				return
			}
			checkMapping := func(revision uint64) {
				t.Helper()
				checkLocal()
				if b.history.Revision() != revision || b.instruction.text() != "" {
					t.Fatal("expected one local status mapping", b.history.Revision(), w.notice)
				}
				want := [][]string{{"Review API", "To do"}, {"Plan tests", "blocked"}, {"Ship patch", "Done"}, {"Check docs", "To do"}}
				view := b.preview.entry.View
				if len(view) != 2 || !reflect.DeepEqual(view[0], saved.View[0]) || !reflect.DeepEqual(view[1].Rows, want) {
					t.Fatal("only exact matches should change", view)
				}
			}
			checkMapping(2)
			screen := composerScreen(t, 140, 32)
			w.paint(screen)
			if text := screenText(screen); !strings.Contains(text, "2 tasks") || strings.Contains(text, w.attachment) {
				t.Error("expected a visible count without private Chat context", text)
			}
			keyboard(w, tcell.KeyCtrlZ)
			checkLocal()
			if !reflect.DeepEqual(b.preview.entry.View, saved.View) {
				t.Fatal("undo must restore both original rows")
			}
			keyboard(w, tcell.KeyCtrlY)
			checkMapping(4)
			keyboard(w, tcell.KeyCtrlS)
			if w.confirm == nil || !saved.Current() || !strings.Contains(w.question, "Blocked") || !strings.Contains(w.question, "To do") || strings.Contains(w.question, w.attachment) {
				t.Fatal("expected local save approval showing only the board diff", w.notice)
			}
			typeText(w, "n")
			checkLocal()
		})
	}
}
