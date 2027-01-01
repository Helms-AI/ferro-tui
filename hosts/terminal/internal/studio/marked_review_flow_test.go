package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMarkedReviewFlow(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{
		{Title: "Draft migration", Status: "To do"},
		{Title: "Review archive", Status: "Done"},
		{Title: "Review API", Status: "In progress"},
		{Title: "Review UI", Status: "To do"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.prefs.ModDirectory = t.TempDir()
	w.prefs.Agent = "offline"
	w.agents = nil
	keyboard(w, tcell.KeyF2)
	w.draft.set("Show open tasks on Desk")
	w.attachment = "private notes"
	keyboard(w, tcell.KeyEnter)
	typeText(w, "migration")
	keyboard(w, tcell.KeyCtrlT)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Review")
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyCtrlT)
	filtered := func() {
		t.Helper()
		rows := w.options()
		if w.menu != taskListMenu || w.query.text() != "Review" || w.choice != 1 || len(rows) != 2 || rows[0].label != "Review API" || rows[1].label != "Review UI" || w.mods.taskTarget.marks.Count() != 2 {
			t.Fatal("expected filtered tasks with Review UI selected and two marks", w.menu, w.query.text(), w.choice)
		}
	}
	review := func() {
		t.Helper()
		keyboard(w, tcell.KeyCtrlG)
		rows := w.options()
		if w.query.text() != "" || len(rows) != 2 || rows[0].label != "Draft migration" || rows[1].label != "Review UI" {
			t.Fatal("expected only marked tasks across filters in saved order", w.menu, w.query.text(), w.notice)
		}
	}
	filtered()
	review()
	keyboard(w, tcell.KeyEscape)
	filtered()
	review()
	if w.choice == 1 {
		keyboard(w, tcell.KeyUp)
	}
	keyboard(w, tcell.KeyCtrlT)
	if rows := w.options(); len(rows) != 1 || rows[0].label != "Review UI" {
		t.Fatal("unmarked task remained in review")
	}
	keyboard(w, tcell.KeyCtrlR)
	b := &w.mods.builder
	text := b.preview.entry.Template
	if w.menu != builderMenu || b.preview.entry.Title != "Task handoff" || !strings.Contains(text, "Review UI · To do") || strings.Contains(text, "Draft migration") || strings.Contains(text, "Review API") || strings.Contains(text, "Review archive") || strings.Contains(text, w.attachment) {
		t.Fatal("expected a handoff containing only the remaining mark", w.menu, w.notice)
	}
	files, err := os.ReadDir(w.prefs.ModDirectory)
	if err != nil || len(files) != 0 || !saved.Current() || len(w.mods.entries) != 1 || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
		t.Fatal("unexpected dispatch, registration, write or context change", err, w.notice)
	}
}
