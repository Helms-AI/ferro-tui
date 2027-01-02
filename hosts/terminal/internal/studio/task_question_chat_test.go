package studio

import (
	"context"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"os"
	"strings"
	"testing"
)

func TestTaskComparisonFromChat(t *testing.T) {
	testTaskComparison(t, false)
}

func TestOpenTaskComparisonFromChat(t *testing.T) {
	testTaskComparison(t, true)
}

func testTaskComparison(t *testing.T, open bool) {
	for _, mode := range []string{"send", "stale", "missing", "omit"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Project board", []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review API", "In progress"}, {"private task", "Done"}, {"Confirm fix", "To do"}}}, {Kind: "text", Value: "private details"}})
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Project board", "project-board"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
			w.prefs.Agent = "codex"
			w.attachment = "private notes"
			calls := make(chan agent.Request, 3)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
			defer w.parallel.stop()
			draft := "Ask Codex about task Review API on Project board: What should we test?"
			if mode == "missing" {
				draft = strings.Replace(draft, "Review API", "Unknown", 1)
			}
			if open {
				draft = "Ask Codex about open tasks on Project board: What should we test?"
				if mode == "missing" {
					draft = strings.Replace(draft, "Project board", "Missing", 1)
				}
			}
			w.draft.set(draft)
			w.submit()
			if !w.localDashboardRequest(draft) || w.confirm != nil || len(calls) != 0 || w.draft.text() != draft {
				t.Fatal("unreviewed share")
			}
			if mode == "missing" {
				if w.menu != "" || w.notice == "" {
					t.Fatal(w.menu)
				}
				return
			}
			if w.menu != "Ask agents" || w.query.text() != "What should we test?" || !w.parallel.form.include {
				t.Fatal(w.menu, w.notice)
			}
			if mode == "omit" {
				keyboard(w, tcell.KeyBacktab)
				typeText(w, " ")
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || strings.Contains(w.question, "private") || strings.Contains(w.question, "Review API") != (mode != "omit") || strings.Contains(w.question, "In progress") != (mode != "omit") || len(calls) != 0 {
				t.Fatal(w.question, w.notice)
			}
			if strings.Contains(w.question, "Confirm fix") != (open && mode != "omit") {
				t.Fatal("incorrect task set", w.question)
			}
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			if mode == "stale" {
				if len(calls) != 0 || w.draft.text() != draft {
					t.Fatal("stale dispatch")
				}
				return
			}
			if len(calls) != 1 || w.attachment != "private notes" {
				t.Fatal("incorrect delivery", w.notice)
			}
			r := <-calls
			if strings.Contains(r.Prompt, "Confirm fix") != (open && mode != "omit") || r.Provider.ID != "codex" || strings.Contains(r.Prompt, "private") || strings.Contains(r.Prompt, "Review API") != (mode != "omit") {
				t.Fatal("incorrect scope")
			}
		})
	}
}
