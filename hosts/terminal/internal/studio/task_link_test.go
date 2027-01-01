package studio

import (
	"context"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestLocalTaskLink(t *testing.T) {
	for _, mode := range []string{"edit", "ask", "empty"} {
		t.Run(mode, func(t *testing.T) {
			view := []mod.Component{{Kind: "navigate", Value: "tasks.local"}}
			if mode != "empty" {
				view = append(view, mod.Component{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review API", "To do"}}})
			}
			m, err := mod.Dashboard("Release", view)
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Release", "release"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.draft.set("private draft")
			w.attachment = "private notes"
			if mode == "ask" {
				w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
			}
			screen := composerScreen(t, 80, 24)
			w.paint(screen)
			keyboard(w, tcell.KeyEnter)
			if mode == "empty" {
				if w.menu != taskEntryMenu || w.input == nil || w.draft.text() != "private draft" || !strings.Contains(w.notice, "Add a task") {
					t.Fatal(w.menu, w.notice)
				}
				return
			}
			if w.menu != taskListMenu || len(w.options()) != 1 || w.options()[0].label != "Review API" {
				t.Fatal("no local task list", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "edit" {
				keyboard(w, tcell.KeyEnter)
				if w.menu != builderMenu || w.confirm != nil || !e.Current() {
					t.Fatal(w.menu, w.notice)
				}
			} else {
				calls := make(chan agent.Request, 1)
				w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
				defer w.parallel.stop()
				for i, option := range w.options() {
					if option.label == "Ask agents" {
						w.choice = i
						keyboard(w, tcell.KeyEnter)
						break
					}
				}
				if w.menu != "Ask agents" || w.query.text() != "" {
					t.Fatal(w.menu, w.notice)
				}
				typeText(w, "What is next?")
				keyboard(w, tcell.KeyEnter)
				if w.confirm == nil || len(calls) != 0 || !strings.Contains(w.question, "Review API") || strings.Contains(w.question, "private") {
					t.Fatal(w.question, w.notice)
				}
				typeText(w, "y")
				finishSideRequests(t, w)
				if len(calls) != 1 {
					t.Fatal(w.notice)
				}
			}
			if w.draft.text() != "private draft" || w.attachment != "private notes" {
				t.Fatal("lost unrelated Chat state")
			}
		})
	}
}
