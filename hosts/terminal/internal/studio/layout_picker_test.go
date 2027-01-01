package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSearchLayoutsFromChat(t *testing.T) {
	for _, request := range []string{"Show my layouts", "/load"} {
		w := fixture(t)
		w.prefs.Layouts["Morning Review"] = node{Pane: "chat"}
		w.prefs.Layouts["Morning Work"] = node{Pane: "tools"}
		w.attachment = "private"
		w.draft.set(request)
		w.submit()
		if w.menu != "Saved layouts" || w.busy != "" {
			t.Fatal("no picker", w.notice)
		}
		typeText(w, "morning r")
		s := composerScreen(t, 40, 14)
		w.paint(s)
		if len(w.options()) != 1 || !strings.Contains(screenText(s), "Morning Review") || !strings.Contains(screenText(s), "Enter Open") {
			t.Fatal(screenText(s))
		}
		keyboard(w, tcell.KeyEscape)
		if w.draft.text() != request || w.attachment != "private" {
			t.Fatal("lost work")
		}
		w.submit()
		typeText(w, "morning w")
		keyboard(w, tcell.KeyEnter)
		if w.name != "Morning Work" || w.layout.Pane != "tools" || w.draft.text() != "" || w.attachment != "private" || len(w.history) != 0 {
			t.Fatal("failed to open", w.name, w.menu, w.notice)
		}
	}
}
func TestOpenNamedLayoutLocally(t *testing.T) {
	w := fixture(t)
	w.prefs.Layouts["Morning Review"] = node{Pane: "chat"}
	w.draft.set("Open saved layout Morning Review")
	w.submit()
	if w.name != "Morning Review" || w.draft.text() != "" {
		t.Fatal("wrong layout", w.notice)
	}
	for _, text := range []string{"Open layout Absent", "/load Missing"} {
		w.draft.set(text)
		w.submit()
		if w.name != "Morning Review" || w.draft.text() != text || w.notice == "" {
			t.Fatal("missing layout lost draft", w.notice)
		}
	}
}
