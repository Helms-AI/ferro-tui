package studio

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestFilteredTaskViewHandoff(t *testing.T) {
	for _, mode := range []string{"preview", "stale", "empty"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{
				{Title: "Review API", Status: "In progress"},
				{Title: "Review archive", Status: "Done"},
				{Title: "Draft migration", Status: "To do"},
				{Title: "Review UI", Status: "To do"},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			keyboard(w, tcell.KeyF2)
			t.Cleanup(w.mods.builder.stop)
			w.prefs.Agent = "offline"
			w.agents = nil
			w.history = []turn{{who: "You", body: "private history"}}
			calls := make(chan agent.Request, 2)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
			const request = "Show open tasks on Desk"
			w.draft.set(request)
			w.attachment = "private notes"
			keyboard(w, tcell.KeyEnter)

			query := "rEVieW"
			if mode == "empty" {
				query = "no results"
			}
			typeText(w, query)
			rows := w.options()
			if w.menu != taskListMenu || w.query.text() != query || w.mods.taskTarget.scope != mod.TasksOpen {
				t.Fatal("expected filtered open tasks", w.menu, w.notice)
			}
			if mode == "empty" {
				if len(rows) != 0 {
					t.Fatal("expected no matches")
				}
			} else {
				if len(rows) != 2 || rows[0].label != "Review API" || rows[1].label != "Review UI" {
					t.Fatal("expected two matching open tasks")
				}
				keyboard(w, tcell.KeyDown)
			}
			expected := saved.Source
			if mode == "stale" {
				expected += " "
				if err := os.WriteFile(saved.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			}
			choice := w.choice
			w.notice = ""
			keyboard(w, tcell.KeyCtrlR)
			b := &w.mods.builder
			if len(calls) != 0 || w.busy != "" || w.confirm != nil || b.replies != nil || b.request.Prompt != "" || len(w.runs.latest) != 0 || len(w.history) != 1 || w.attachment != "private notes" || len(w.mods.entries) != 1 {
				t.Fatal("handoff dispatched work, registered a Mod or changed Chat", w.menu, w.notice)
			}
			if data, err := os.ReadFile(saved.Path); err != nil || string(data) != expected {
				t.Fatal("handoff changed the original board", err)
			}
			if mode != "preview" {
				if w.menu != taskListMenu || w.query.text() != query || w.choice != choice || w.notice == "" || w.draft.text() != request || b.history.Revision() != 0 || len(w.options()) != len(rows) {
					t.Fatal("expected local correction without leaving filtered tasks", w.menu, w.notice, w.query.text())
				}
				return
			}
			if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 {
				t.Fatal("expected new local handoff draft", w.menu, w.notice)
			}
			form := b.preview.entry
			if form.Title != "Task handoff" || form.SchemaVersion != 1 || len(form.Commands) != 1 || form.Commands[0].Action != "render" || len(form.Fields) != 3 {
				t.Fatal("expected a render-only Task handoff")
			}
			for _, want := range []string{"Review API", "In progress", "Review UI", "To do"} {
				if !strings.Contains(form.Template, want) {
					t.Errorf("missing %q in handoff", want)
				}
			}
			raw, err := json.Marshal(form.Manifest)
			if err != nil {
				t.Fatal(err)
			}
			for _, excluded := range []string{query, "Review archive", "Draft migration", "private history", w.attachment, request, saved.Path} {
				if strings.Contains(string(raw), excluded) {
					t.Errorf("unrelated content %q in handoff", excluded)
				}
			}
		})
	}
}
