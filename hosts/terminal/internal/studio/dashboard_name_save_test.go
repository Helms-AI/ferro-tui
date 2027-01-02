package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestKeepAnotherProjectBoard(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Project board", []mod.TaskSnapshot{{Title: "Original task", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "project-board", "Project board"
	w, old := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.prefs.ModDirectory = t.TempDir()
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.history = []turn{{who: "You", body: "Plan"}, {who: "Codex", body: "- [x] Review API"}}
	w.draft.set("Turn this checklist into a project board")
	w.submit()
	keyboard(w, tcell.KeyCtrlS)
	s := composerScreen(t, 100, 30)
	w.paint(s)
	if w.menu != wizardMenu || !strings.Contains(screenText(s), "Dashboard · Project board 2") {
		t.Fatal("conflicting name in review", w.menu, w.mods.wizard.name)
	}
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	e := w.modNamed("project-board-2")
	if e == nil || e.Name != "Project board 2" || e.Title != e.Name || e.ChatEnabled || !e.Current() || !old.Current() || !strings.Contains(e.Source, "Review API") || strings.Contains(e.Source, "Original task") {
		t.Fatal("boards were not independent", w.notice)
	}
}
