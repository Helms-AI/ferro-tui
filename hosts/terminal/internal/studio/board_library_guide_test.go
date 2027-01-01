package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestBoardGuideAndEmptyState(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	keyboard(w, tcell.KeyF2)
	w.draft.set("Show Mod commands")
	w.submit()
	typeText(w, "saved boards")
	if len(w.options()) != 1 {
		t.Fatal("missing board guide")
	}
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "Show project boards" || !w.localDashboardRequest(w.draft.text()) {
		t.Fatal(w.menu, w.draft.text())
	}
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 45, 15)
	w.paint(s)
	if text := screenText(s); !strings.Contains(text, "No available project boards") || !strings.Contains(text, "Build a project board") {
		t.Fatal(text)
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != "Show project boards" {
		t.Fatal("lost original message")
	}
	w.draft.set("List completed tasks")
	w.submit()
	w.paint(s)
	if !strings.Contains(screenText(s), "No boards with completed tasks") {
		t.Fatal(screenText(s))
	}
}
