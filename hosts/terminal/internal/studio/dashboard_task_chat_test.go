package studio

import (
	"fmt"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestLocalTaskProgress(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Build a Git dashboard")
	w.submit()
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	screen := composerScreen(t, 140, 24)
	edit := func(text string) {
		t.Helper()
		rev := b.history.Revision()
		typeText(w, text)
		keyboard(w, tcell.KeyEnter)
		if b.history.Revision() != rev+1 || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || len(w.runs.latest) != 0 {
			t.Fatal("missing local edit", text, w.notice)
		}
		w.paint(screen)
	}
	edit("Add Agent monitor as a tab")
	edit("Add task Review API")
	check := func(status string) {
		t.Helper()
		w.paint(screen)
		if b.preview.dashboard.tabs["/0"] != 0 || !strings.Contains(screenText(screen), "Review API") || !strings.Contains(screenText(screen), status) {
			t.Fatal(status, screenText(screen))
		}
	}
	check("To do")
	edit("Start task Review API")
	check("In progress")
	edit("Complete task Review API")
	check("Done")
	keyboard(w, tcell.KeyCtrlZ)
	check("In progress")
	keyboard(w, tcell.KeyCtrlY)
	check("Done")
	edit("Reopen task Review API")
	check("To do")
	for i := 1; i < 23; i++ {
		edit(fmt.Sprintf("Add task Review item %d", i))
	}
	if !strings.Contains(screenText(screen), "Review item 22") {
		t.Fatal("new task offscreen")
	}
	edit("Complete task Review API")
	check("Done")
}

func TestTaskRevealUsesExactCatalogIdentity(t *testing.T) {
	var d dashboardView
	view := []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"ſcan", "Done"}, {" Scan ", "In progress"}}}}
	if got := d.locateTask(view, "", "scan"); got != "In progress" {
		t.Fatal("revealed different row", got)
	}
}
