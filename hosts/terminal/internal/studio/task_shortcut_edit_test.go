package studio

import (
	"context"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskShortcutEditFromChat(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{
		{Kind: "navigate", Value: "tasks.local"},
		{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review API", "In progress"}, {"Plan tests", "To do"}}},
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
	typeText(w, "Edit dashboard Desk: Add links for each task status")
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
	checkLinks := func(revision uint64) {
		t.Helper()
		checkLocal()
		if b.history.Revision() != revision || b.instruction.text() != "" {
			t.Fatal("expected one local edit adding four task status links", b.history.Revision(), b.instruction.text(), w.notice)
		}
		want := map[string]int{"tasks.open": 1, "tasks.active": 1, "tasks.pending": 1, "tasks.completed": 1}
		var original []mod.Component
		for _, c := range b.preview.entry.View {
			if _, ok := want[c.Value]; ok && c.Kind == "navigate" {
				want[c.Value]--
			} else {
				original = append(original, c)
			}
		}
		for id, remaining := range want {
			if remaining != 0 {
				t.Fatalf("expected one link to %s, got %d", id, 1-remaining)
			}
		}
		if !reflect.DeepEqual(original, saved.View) {
			t.Fatal("status links changed the existing board")
		}
	}
	checkLinks(2)
	keyboard(w, tcell.KeyCtrlZ)
	checkLocal()
	if !reflect.DeepEqual(b.preview.entry.View, saved.View) {
		t.Fatal("one undo must restore the entire board")
	}
	keyboard(w, tcell.KeyCtrlY)
	checkLinks(4)
}
