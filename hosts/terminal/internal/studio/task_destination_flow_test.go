package studio

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestSavedTaskDestinations(t *testing.T) {
	tasks := [][]string{{"Review API", "In progress"}, {"Ship patch", "Done"}, {"Plan tests", "To do"}}
	for _, tc := range []struct {
		destination string
		scope       mod.TaskScope
		want        []int
	}{
		{"tasks.open", mod.TasksOpen, []int{0, 2}},
		{"tasks.active", mod.TasksActive, []int{0}},
		{"tasks.pending", mod.TasksPending, []int{2}},
		{"tasks.completed", mod.TasksCompleted, []int{1}},
	} {
		for _, mode := range []string{"open", "empty", "stale"} {
			t.Run(tc.destination+"/"+mode, func(t *testing.T) {
				rows := tasks
				if mode == "empty" {
					rows = tasks[1:2]
					if tc.scope == mod.TasksCompleted {
						rows = tasks[:1]
					}
				}
				m, err := mod.Dashboard("Desk", []mod.Component{
					{Kind: "navigate", Value: tc.destination},
					{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: rows},
				})
				if err != nil {
					t.Fatal(err)
				}
				m.Name, m.ID = "Desk", "desk"
				w, saved := withMod(t, m, nil)
				t.Cleanup(w.mods.stop)
				t.Cleanup(w.parallel.stop)
				w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
				calls := make(chan agent.Request, 1)
				w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
					calls <- r
					emit("ok")
					return nil
				}
				w.draft.set("unrelated draft")
				w.attachment = "private notes"
				w.paint(composerScreen(t, 100, 28))
				expected := saved.Source
				if mode == "stale" {
					expected += " "
					if err := os.WriteFile(saved.Path, []byte(expected), 0600); err != nil {
						t.Fatal(err)
					}
				}
				keyboard(w, tcell.KeyEnter)
				switch mode {
				case "stale":
					if w.menu != "" || !strings.Contains(strings.ToLower(w.notice), "changed") {
						t.Fatal("stale link should request reopening", w.menu, w.notice)
					}
				case "empty":
					if w.menu != "" || !strings.Contains(w.notice, "No "+strings.ToLower(string(tc.scope))) {
						t.Fatal("missing empty scope guidance", w.menu, w.notice)
					}
				case "open":
					options := w.options()
					if w.menu != taskListMenu || len(options) != len(tc.want) || w.mods.taskTarget.scope != tc.scope || w.mods.taskTarget.fromChat {
						t.Fatal("incorrect dashboard task scope", w.menu, w.notice, len(options))
					}
					for i, index := range tc.want {
						if options[i].label != tasks[index][0] || options[i].detail != tasks[index][1] {
							t.Fatal("unexpected task", options[i].label, options[i].detail)
						}
					}
					keyboard(w, tcell.KeyEscape)
				}
				if w.menu != "" || w.active().Mod != m.ID || w.draft.text() != "unrelated draft" || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || len(calls) != 0 {
					t.Fatal("navigation changed Chat, left dashboard or dispatched work", w.menu, w.notice)
				}
				if data, err := os.ReadFile(saved.Path); err != nil || string(data) != expected {
					t.Fatal("navigation changed saved dashboard", err)
				}
			})
		}
	}
}
