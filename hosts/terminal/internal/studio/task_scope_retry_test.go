package studio

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestScopedComparisonRetryRechecksBoard(t *testing.T) {
	for _, files := range []bool{false, true} {
		t.Run(map[bool]string{false: "direct", true: "file review"}[files], func(t *testing.T) { checkScopedRetry(t, files) })
	}
}
func checkScopedRetry(t *testing.T, files bool) {
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Ship API", Status: "Done"}, {Title: "Review", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	keyboard(w, tcell.KeyF2)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
	w.prefs.Agent = "codex"
	calls := make(chan agent.Request, 2)
	w.parallel.stream = func(_ context.Context, r agent.Request, _ func(string)) error {
		calls <- r
		return errors.New("interrupted")
	}
	w.draft.set("Ask Codex about completed tasks on Desk: Summarize")
	w.submit()
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, "Task: Ship API") || strings.Contains(w.question, "Task: Review") {
		t.Fatal("missing scoped send review", w.notice)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	thread := w.parallel.session("codex")
	if len(calls) != 1 || thread.failed == nil || w.active().Agent != "codex" {
		t.Fatal("expected interrupted comparison", w.notice)
	}
	keyboard(w, tcell.KeyCtrlY)
	draft := "Summarize"
	if thread.draft.text() != draft {
		t.Fatal("missing draft")
	}
	if files {
		rangeSources(t, w)
		draft += " @main.ferro"
		thread.draft.set(draft)
		keyboard(w, tcell.KeyEnter)
		if w.confirm == nil {
			t.Fatal("expected file review", w.notice)
		}
	}
	if err := os.WriteFile(e.Path, []byte(strings.Replace(e.Source, "Ship API", "Ship CLI", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	if e.Current() {
		t.Fatal("test board must have changed")
	}
	if files {
		typeText(w, "y")
	} else {
		keyboard(w, tcell.KeyEnter)
	}
	finishSideRequests(t, w)
	if len(calls) != 1 || thread.draft.text() != draft || w.confirm != nil || !strings.Contains(strings.ToLower(w.notice), "changed") {
		t.Fatalf("stale task retry: %d calls, draft %q, notice %q", len(calls), thread.draft.text(), w.notice)
	}
}
