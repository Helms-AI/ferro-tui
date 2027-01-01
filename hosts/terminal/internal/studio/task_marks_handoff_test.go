package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMarkedTaskHandoff(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{
		{Title: "Draft", Status: "To do"}, {Title: "Shipped", Status: "Done"}, {Title: "Excluded", Status: "In progress"}, {Title: "Build", Status: "In progress"},
	})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.prefs.Agent = "offline"
	w.agents = nil
	keyboard(w, tcell.KeyF2)
	w.draft.set("Show open tasks on Desk")
	w.attachment = "private"
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "^T Mark") {
		t.Error("missing mark hint", screenText(s))
	}
	typeText(w, "Build")
	keyboard(w, tcell.KeyCtrlT)
	keyboard(w, tcell.KeyCtrlU)
	keyboard(w, tcell.KeyCtrlT)
	keyboard(w, tcell.KeyEnter)
	rows := w.options()
	rows[len(rows)-1].choose()
	w.paint(s)
	if !strings.Contains(screenText(s), "2 marked") || !strings.Contains(screenText(s), "◆ Build") {
		t.Error("missing marks", screenText(s))
	}
	typeText(w, "Excluded")
	keyboard(w, tcell.KeyCtrlR)
	text := w.mods.builder.preview.entry.Template
	if w.menu != builderMenu || !strings.Contains(text, "Draft · To do") || !strings.Contains(text, "Build · In progress") || strings.Index(text, "Draft") > strings.Index(text, "Build") || strings.Contains(text, "Excluded") || strings.Contains(text, "Shipped") || w.attachment != "private" || !e.Current() || w.confirm != nil || w.busy != "" {
		t.Fatal("expected marked handoff", w.menu, text)
	}
}
