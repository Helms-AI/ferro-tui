package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBoardReturnRefreshesEligibility(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	for _, id := range []string{"api", "web"} {
		name := "Team " + id
		board, err := mod.ProjectBoardWithTasks(name, []mod.TaskSnapshot{{Title: "Review " + id, Status: "In progress"}, {Title: "Archive " + id, Status: "Done"}})
		if err != nil {
			t.Fatal(err)
		}
		board.ID, board.Name = id, name
		if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
			t.Fatal(err)
		}
	}
	scan := func(disabled string) {
		t.Helper()
		entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		for i := range entries {
			if entries[i].ID == disabled {
				entries[i].Disabled = true
			}
		}
		w.receiveMods(modEvent{done: true, entries: entries})
	}
	scan("")
	const request = "Show active tasks"
	const filter = "tEaM"
	w.draft.set(request)
	w.attachment = "private notes"
	keyboard(w, tcell.KeyEnter)
	typeText(w, filter)
	original := w.options()
	if w.menu != projectBoardsMenu || len(original) != 2 {
		t.Fatal("expected two matching boards", w.menu, w.notice)
	}
	removed, remaining := original[0], original[1]
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if w.menu != taskListMenu || w.mods.taskTarget.board.id != remaining.detail {
		t.Fatal("expected selected task list", w.menu, w.notice)
	}
	typeText(w, "Review")
	scan(removed.detail)
	keyboard(w, tcell.KeyEscape)
	if w.menu != projectBoardsMenu || w.query.text() != filter {
		t.Fatal("expected original board search after Escape", w.menu, w.query.text(), w.notice)
	}
	if rows := w.options(); len(rows) != 1 || rows[0].detail != remaining.detail || w.choice != 0 {
		t.Fatal("expected only the remaining eligible board", len(rows), w.choice)
	}
	notice := w.notice
	for _, stale := range []option{removed, remaining} {
		stale.choose()
		if w.menu != projectBoardsMenu || w.query.text() != filter || w.notice != notice {
			t.Fatal("stale picker callback remained live", w.menu, w.notice)
		}
	}
	keyboard(w, tcell.KeyEnter)
	if rows := w.options(); w.menu != taskListMenu || len(rows) != 1 || rows[0].label != "Review "+remaining.detail || w.mods.taskTarget.scope != mod.TasksActive {
		t.Fatal("fresh picker lost task scope", w.menu, w.notice)
	}
	if w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 {
		t.Fatal("navigation changed Chat")
	}
}
