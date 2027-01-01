package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func taskShortcutFixture(t *testing.T) *workspace {
	t.Helper()
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Review", Status: "Done"}, {Title: "Ship", Status: "To do"}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Desk", "desk"
	w, _ := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	keyboard(w, tcell.KeyF2)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
	w.prefs.Agent = "codex"
	w.draft.set("Show tasks on Desk")
	w.submit()
	return w
}
func TestTaskViewComparisonShortcut(t *testing.T) {
	w := taskShortcutFixture(t)
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "^K Ask") {
		t.Error(screenText(screen))
	}
	typeText(w, "unmatched")
	keyboard(w, tcell.KeyCtrlK)
	w.paint(screen)
	if w.menu != taskListMenu || strings.Contains(screenText(screen), "^K Ask") || w.query.text() != "unmatched" {
		t.Fatal("expected empty search retained", screenText(screen))
	}
	keyboard(w, tcell.KeyCtrlU)
	keyboard(w, tcell.KeyCtrlK)
	if w.menu != "Ask agents" || w.parallel.form.context.body != "Task: Review\nStatus: Done\n\nTask: Ship\nStatus: To do" || w.confirm != nil {
		t.Fatal(w.menu, w.notice, w.parallel.form.context)
	}
}

func TestSingleTaskComparisonReturnsToSearch(t *testing.T) {
	w := taskShortcutFixture(t)
	typeText(w, "shi")
	keyboard(w, tcell.KeyEnter)
	for i, opt := range w.options() {
		if opt.label == "Ask agents" {
			w.choice = i
			keyboard(w, tcell.KeyEnter)
			break
		}
	}
	if w.menu != "Ask agents" {
		t.Fatal(w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != taskListMenu || w.query.text() != "shi" || len(w.options()) != 1 || w.options()[0].label != "Ship" {
		t.Fatal("lost task filter", w.menu, w.notice)
	}
}
