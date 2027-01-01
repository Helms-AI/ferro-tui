package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestExplorerPreviewFromChat(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private notes"
	w.draft.set("Build me a project explorer beside Chat")
	if !w.localDashboardRequest(w.draft.text()) {
		t.Fatal("missing local request")
	}
	w.submit()
	if w.menu != builderMenu || w.mods.builder.preview.entry.Title != "Project explorer" {
		t.Fatal(w.menu, w.notice)
	}
	screen := composerScreen(t, 100, 26)
	w.paint(screen)
	for _, label := range []string{"Open Project files", "Branch", "Open Runs"} {
		if !strings.Contains(screenText(screen), label) {
			t.Fatal(screenText(screen))
		}
	}
	keyboard(w, tcell.KeyCtrlS)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Save Mod") || w.attachment != "private notes" || w.busy != "" || w.mods.builder.request.Prompt != "" || len(w.layout.leaves()) != 1 {
		t.Fatal(screenText(screen))
	}
}
