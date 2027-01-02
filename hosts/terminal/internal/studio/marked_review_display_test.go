package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMarkedReviewDisplay(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Review API", Status: "To do"}, {Title: "Ship", Status: "To do"}, {Title: "Review UI", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Desk", "desk"
	w, _ := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	keyboard(w, tcell.KeyF2)
	w.draft.set("Show pending tasks on Desk")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlT)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyCtrlT)
	typeText(w, "nothing")
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "^G View") {
		t.Error(screenText(s))
	}
	keyboard(w, tcell.KeyCtrlG)
	w.paint(s)
	if !strings.Contains(screenText(s), "^G Back") || strings.Contains(screenText(s), "Ship") || len(w.options()) != 2 {
		t.Fatal(screenText(s))
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyCtrlT)
	if w.choice != 0 || len(w.options()) != 1 {
		t.Fatal("invalid cursor after removing last row")
	}
	keyboard(w, tcell.KeyEscape)
	if w.query.text() != "nothing" || len(w.options()) != 0 || w.choice != 0 || w.menu != taskListMenu {
		t.Fatal("lost empty filter")
	}
}
