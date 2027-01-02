package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"os"
	"strings"
	"testing"
)

func TestRejectedDependencyReviewBeforeRescan(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:brief"}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Desk", "desk"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Create missing workflow brief for dashboard Desk")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyCtrlS)
	if w.menu != wizardMenu {
		t.Fatal(w.menu, w.notice)
	}
	if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "Enter Keep") {
		t.Fatal("paint must use only catalog snapshot")
	}
	keyboard(w, tcell.KeyEnter)
	w.notice = "Other activity"
	w.paint(s)
	if !strings.Contains(screenText(s), "Dashboard changed") || strings.Contains(screenText(s), "Enter Keep") {
		t.Fatal("rejection not retained", screenText(s))
	}
}
