package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestEditFromChecks(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Project board", []mod.TaskSnapshot{{Title: "Work task", Status: "Done"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "project-board", "Project board"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "mod", Mod: e.ID}, 0
	s := composerScreen(t, 110, 30)
	w.paint(s)
	typeText(w, "c")
	w.paint(s)
	keyboard(w, tcell.KeyDown)
	w.paint(s)
	if !strings.Contains(screenText(s), "▌↵ Open Runs") {
		t.Fatal("not on Runs")
	}
	typeText(w, "/")
	w.paint(s)
	if w.menu != builderMenu || !strings.Contains(screenText(s), "Open Runs · Preview") || strings.Contains(screenText(s), "Work task") {
		t.Fatal("editor lost Checks")
	}
	typeText(w, "Remove link to Runs")
	keyboard(w, tcell.KeyEnter)
	w.paint(s)
	if w.mods.builder.history.Revision() != 2 || strings.Contains(screenText(s), "Open Runs · Preview") || !strings.Contains(screenText(s), "Run tests · Preview") || !e.Current() {
		t.Fatal(w.notice)
	}
}
