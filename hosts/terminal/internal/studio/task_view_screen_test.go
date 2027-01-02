package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskViewEmptyAndHeader(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Draft", Status: "Done"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	keyboard(w, tcell.KeyF2)
	w.draft.set("Show active tasks on Desk")
	w.submit()
	if w.menu != "" || !strings.Contains(w.notice, "No active tasks") || w.draft.text() != "Show active tasks on Desk" || !e.Current() {
		t.Fatal("empty filter should leave request editable", w.menu, w.notice)
	}
	w.draft.set("Show completed tasks on Desk")
	w.submit()
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if w.menu != taskListMenu || !strings.Contains(screenText(s), "Completed tasks") || !strings.Contains(screenText(s), "Draft") {
		t.Fatal(screenText(s))
	}
}
