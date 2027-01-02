package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestExplainLiveSelection(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Project board", []mod.TaskSnapshot{{Title: "private task", Status: "Done"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "project-board", "Project board"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout = node{Pane: "mod", Mod: e.ID}
	w.focus = 0
	w.ready["test"] = true
	s := composerScreen(t, 100, 30)
	w.paint(s)
	typeText(w, "c")
	w.paint(s)
	keyboard(w, tcell.KeyDown)
	w.paint(s)
	keyboard(w, tcell.KeyDown)
	w.paint(s)
	if !strings.Contains(screenText(s), "▌↵ Run tests") {
		t.Fatal(screenText(s))
	}
	typeText(w, "?")
	w.paint(s)
	if w.menu != dashboardInspector || !strings.Contains(screenText(s), "▌ Run tests") || strings.Contains(screenText(s), "private task") || w.confirm != nil || len(w.runs.latest) != 0 {
		t.Fatal("missing selected explanation", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	w.paint(s)
	if w.menu != "" || !strings.Contains(screenText(s), "▌↵ Run tests") || !strings.Contains(w.footer(40), "? Explain") {
		t.Fatal("lost selection or hint", w.menu, w.footer(40))
	}
}
