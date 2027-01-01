package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestProjectBoardFromChat(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private context"
	w.draft.set("Show Mod commands")
	w.submit()
	typeText(w, "Project board")
	if len(w.options()) != 1 {
		t.Fatal("project board not discoverable")
	}
	keyboard(w, tcell.KeyEnter)
	const request = "Build a project management workspace"
	if w.draft.text() != request || !w.localDashboardRequest(request) {
		t.Fatal("not local", w.draft.text())
	}
	w.submit()
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "Project board" {
		t.Fatal(w.menu, w.notice)
	}
	screen := composerScreen(t, 144, 32)
	draw := func(want string) {
		t.Helper()
		w.paint(screen)
		if got := screenText(screen); !strings.Contains(got, want) || strings.Contains(got, "private") {
			t.Fatal(got)
		}
	}
	draw("Branch")
	typeText(w, "a")
	draw("Ask agents")
	typeText(w, "c")
	draw("Run tests")
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add task Review API")
	keyboard(w, tcell.KeyEnter)
	draw("Review API")
	if w.busy != "" || w.confirm != nil || w.parallel.busy() || len(w.runs.latest) > 0 || b.request.Prompt != "" || w.attachment != "private context" {
		t.Fatal("unexpected dispatch or attachment consumption")
	}
}
