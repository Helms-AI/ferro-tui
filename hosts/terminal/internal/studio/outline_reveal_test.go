package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestOutlineRevealsChecksThroughHistory(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Project board", []mod.TaskSnapshot{{Title: "Original task", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "project-board", "Project board"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.agents = nil
	w.prefs.Agent = "offline"
	w.attachment = "private notes"
	w.draft.set("Explain dashboard Project board")
	w.submit()
	screen := composerScreen(t, 120, 32)
	w.paint(screen)
	keyboard(w, tcell.KeyEnd)
	w.paint(screen)
	if w.menu != dashboardInspector || !strings.Contains(screenText(screen), "▌ Run tests") {
		t.Fatal("expected Run tests selected in outline", screenText(screen))
	}
	typeText(w, "/")
	b := &w.mods.builder
	if w.menu != builderMenu || b.focus || b.history.Revision() != 1 {
		t.Fatal("expected staged removal with instruction focused", w.menu, w.notice)
	}
	check := func(button bool) {
		t.Helper()
		w.paint(screen)
		shown := screenText(screen)
		if !strings.Contains(shown, "Open Runs · Preview") || strings.Contains(shown, "Run tests · Preview") != button || strings.Contains(shown, "Original task") {
			t.Fatalf("expected Checks preview with button=%t, got %s", button, shown)
		}
		for _, cell := range b.preview.dashboard.cells {
			if cell.action != "" {
				t.Fatal("actionable preview", cell.action)
			}
		}
		if w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || w.attachment != "private notes" || !saved.Current() {
			t.Fatal("preview dispatched, saved or consumed Chat context")
		}
	}
	check(true)
	screen.SetSize(40, 14)
	keyboard(w, tcell.KeyTab)
	check(true)
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyTab)
	check(false)
	keyboard(w, tcell.KeyTab)
	screen.SetSize(120, 32)
	check(false)
	keyboard(w, tcell.KeyCtrlZ)
	check(true)
	keyboard(w, tcell.KeyCtrlY)
	check(false)
}
