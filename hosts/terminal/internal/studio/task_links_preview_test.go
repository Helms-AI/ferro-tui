package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestRevealTaskStatusLinks(t *testing.T) {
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
	typeText(w, "Add links for each task status then run tests")
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.mods.builder.history.Revision() != 1 || !strings.Contains(w.notice, "Add links for each task status") {
		t.Error("compound edit needs local correction", w.notice)
	}
	if w.confirm != nil {
		return
	}
	w.mods.builder.instruction.set("Please add links for each task status.")
	keyboard(w, tcell.KeyEnter)
	w.paint(s)
	if w.mods.builder.history.Revision() != 2 || !strings.Contains(screenText(s), "Show active tasks · Preview") || strings.Contains(screenText(s), "Open Runs · Preview") || !e.Current() {
		t.Fatal("new links not visible in Work tab", w.notice)
	}
}
