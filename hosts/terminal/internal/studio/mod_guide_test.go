package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestBrowseModCommands(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private notes"
	const request = "Show Mod commands"
	w.draft.set(request)
	w.submit()
	if w.menu != "Mod commands" || !w.localDashboardRequest(request) || len(w.options()) < 6 {
		t.Fatal("missing local commands", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != request {
		t.Fatal("lost guide request")
	}
	w.submit()
	typeText(w, "import")
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "Import") || !strings.Contains(screenText(s), "Enter Draft") {
		t.Fatal(screenText(s))
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "" || !strings.Contains(strings.ToLower(w.draft.text()), "import workflow template") || w.attachment != "private notes" || w.confirm != nil || w.input != nil || len(w.history) != 0 || w.busy != "" {
		t.Fatal("staging executed or lost context", w.menu, w.draft.text())
	}
	w.submit()
	if w.menu != workflowFileField {
		t.Fatal("invalid staged request", w.menu, w.notice)
	}
}

func TestModGuideDoesNotOverwriteNewDraft(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("What can I do with Mods?")
	w.submit()
	if len(w.options()) == 0 {
		t.Fatal("empty guide")
	}
	choose := w.options()[0].choose
	w.draft.set("new unsent reply")
	choose()
	if w.draft.text() != "new unsent reply" {
		t.Fatal("newer draft lost")
	}
}
