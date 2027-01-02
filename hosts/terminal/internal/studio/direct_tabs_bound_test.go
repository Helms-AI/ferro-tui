package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDirectEditKeepsBoundDashboardTab(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Project board", []mod.TaskSnapshot{{Title: "Original task", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "project-board", "Project board"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.agents = nil
	w.prefs.Agent = "offline"
	w.layout, w.focus = node{Pane: "tools"}, 0
	w.prefs.Panes = map[string]paneBinding{"tools": {Dashboard: saved.ID, Path: saved.Path}}
	w.draft.set("unsent Chat draft")
	w.attachment = "private notes"
	screen := composerScreen(t, 120, 32)
	w.paint(screen)
	typeText(w, "c")
	w.paint(screen)
	if got := screenText(screen); !strings.Contains(got, "Run tests") || strings.Contains(got, "Original task") {
		t.Fatal("failed to select Checks in Tools", got)
	}
	typeText(w, "/")
	w.paint(screen)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original == nil || b.original.Path != saved.Path || b.boundOrigin != w.active().local() || b.focus {
		t.Fatal("expected local edit of bound dashboard", w.menu, w.notice)
	}
	if w.draft.text() != "unsent Chat draft" || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || b.request.Prompt != "" || !saved.Current() {
		t.Fatal("lost Chat context or started work")
	}
	if got := screenText(screen); !strings.Contains(got, "Run tests · Preview") || !strings.Contains(got, "Open Runs · Preview") || strings.Contains(got, "Original task") {
		t.Fatal("expected Checks in bound dashboard preview", got)
	}
}
