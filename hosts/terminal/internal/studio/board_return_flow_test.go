package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBoardReturnAfterFilteredComparison(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	t.Cleanup(w.parallel.stop)
	for _, name := range []string{"Team API", "Team UI", "Operations"} {
		board, err := mod.ProjectBoardWithTasks(name, []mod.TaskSnapshot{
			{Title: "Review design", Status: "To do"},
			{Title: "Ship patch", Status: "To do"},
			{Title: "Review changes", Status: "In progress"},
			{Title: "Review release", Status: "Done"},
		})
		if err != nil {
			t.Fatal(err)
		}
		board.Name, board.ID = name, modID(name)
		if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
	w.prefs.Agent = "codex"
	const request = "Show open tasks"
	const filter = "tEaM"
	w.draft.set(request)
	w.attachment = "private notes"
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Project boards" || len(w.options()) != 3 {
		t.Fatal("expected all three open boards", w.menu, w.notice)
	}
	typeText(w, filter)
	keyboard(w, tcell.KeyDown)
	boards := w.options()
	if len(boards) != 2 || w.choice != 1 {
		t.Fatal("missing second board selection")
	}
	selected := boards[1].label
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Review")
	keyboard(w, tcell.KeyDown)
	checkTasks := func() {
		t.Helper()
		rows := w.options()
		if w.menu != taskListMenu || w.mods.taskTarget.board.name != selected || w.mods.taskTarget.scope != mod.TasksOpen || w.query.text() != "Review" || w.choice != 1 || len(rows) != 2 || rows[1].label != "Review changes" {
			t.Fatal("lost task selection", w.menu, w.query.text(), w.choice, w.notice)
		}
	}
	checkTasks()
	keyboard(w, tcell.KeyCtrlK)
	if w.menu != "Ask agents" || !strings.Contains(w.parallel.form.context.body, "Review changes") {
		t.Fatal("expected task comparison", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	checkTasks()
	keyboard(w, tcell.KeyEscape)
	if rows := w.options(); w.menu != "Project boards" || w.query.text() != filter || w.choice != 1 || len(rows) != 2 || rows[1].label != selected {
		t.Fatal("lost board picker, query or selection", w.menu, w.query.text(), w.choice, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.active().Pane != "chat" || w.draft.text() != request || w.attachment != "private notes" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 {
		t.Fatal("expected original Chat without dispatch", w.menu, w.notice)
	}
}
