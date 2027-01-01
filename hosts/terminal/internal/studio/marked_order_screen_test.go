package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestMarkedOrderScreen(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Create a dashboard called Ops from a template")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "git dashboard")
	keyboard(w, tcell.KeyTab)
	screen := composerScreen(t, 80, 22)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "^R Review") {
		t.Fatal("missing mark review hint")
	}
	keyboard(w, tcell.KeyCtrlR)
	w.paint(screen)
	got := screenText(screen)
	if !strings.Contains(got, "Reorder") || !strings.Contains(got, "Git dashboard") || strings.Contains(got, "Search git") {
		t.Fatal(got)
	}
}
