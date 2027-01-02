package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardStarterCorrections(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Please build me a dashboard named Weekly from a template."
	for _, text := range []string{request + " Then run tests", request + "\nPublish", "Create a dashboard called Notes | run from a template", "Create a dashboard called A/B from a template"} {
		w.notice = ""
		w.draft.set(text)
		if !w.localDashboardRequest(text) || !w.modChat(text) || w.menu != "" || w.draft.text() != text || w.notice == "" || strings.Contains(w.notice, "workflow") {
			t.Fatalf("local dashboard correction missing for %q: %q", text, w.notice)
		}
	}
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Choose dashboard template" {
		t.Fatal(w.menu, w.notice)
	}
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Enter Preview") {
		t.Fatal(screenText(screen))
	}
	row := w.options()[0]
	keyboard(w, tcell.KeyEsc)
	row.choose()
	if w.draft.text() != request || w.menu != "" || w.mods.builder.history.Revision() != 0 {
		t.Fatal("canceled row still active")
	}
}
