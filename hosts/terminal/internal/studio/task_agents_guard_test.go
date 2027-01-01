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

func TestTaskAgentsGuard(t *testing.T) {
	for _, mode := range []string{"stale before opening", "draft changed", "tampered after preview"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Project board", []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review API", "In progress"}, {"private task", "Done"}}}})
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
			w.attachment = "private attachment"
			calls := make(chan agent.Request, 3)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
			defer w.parallel.stop()
			draft := "Show tasks on Project board"
			w.draft.set(draft)
			w.submit()
			if w.menu != taskListMenu {
				t.Fatal("missing task list", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != taskActionsMenu {
				t.Fatal("missing actions", w.menu)
			}
			for range w.options() {
				if w.options()[w.choice].label == "Ask agents" {
					break
				}
				keyboard(w, tcell.KeyDown)
			}
			if w.options()[w.choice].label != "Ask agents" {
				t.Fatal("missing Ask agents action")
			}
			tamper := func() {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			switch mode {
			case "stale before opening":
				tamper()
			case "draft changed":
				draft = "my replacement draft"
				w.draft.set(draft)
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "tampered after preview" {
				if w.menu != "Ask agents" || !w.parallel.form.include {
					t.Fatal("missing comparison", w.menu, w.notice)
				}
				typeText(w, "What should we test?")
				keyboard(w, tcell.KeyEnter)
				if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, "Review API") || !strings.Contains(w.question, "In progress") || strings.Contains(w.question, "private") || len(calls) != 0 {
					t.Fatal("missing scoped review", w.question, w.notice)
				}
				tamper()
				typeText(w, "y")
			} else if w.menu == "Ask agents" || w.confirm != nil || w.notice == "" {
				t.Fatal("stale activation", w.menu, w.notice)
			}
			finishSideRequests(t, w)
			if len(calls) != 0 || w.draft.text() != draft || w.attachment != "private attachment" {
				t.Fatal("unexpected send or lost draft/attachment", w.notice)
			}
		})
	}
}
