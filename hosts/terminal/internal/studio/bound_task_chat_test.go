package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskReviewInReplacedChatIsIndependent(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "tasks.pending"}, {Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Release", "To do"}}}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Panes = map[string]paneBinding{"chat": {Dashboard: e.ID, Path: e.Path}}
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.draft.set("unrelated Chat text")
	w.attachment = "private"
	screen := composerScreen(t, 100, 28)
	w.paint(screen)
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	if w.menu != taskListMenu {
		t.Fatal(screenText(screen))
	}
	if !strings.Contains(screenText(screen), "^K Ask") {
		t.Error("missing task shortcut")
	}
	keyboard(w, tcell.KeyCtrlK)
	if w.menu != "Ask agents" || w.parallel.form.original != "" || w.canAskAgents() {
		t.Fatal("expected only task-specific comparison with independent draft", w.menu, w.notice)
	}
	typeText(w, "Review")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "Release") || strings.Contains(w.question, "private") || strings.Contains(w.question, "unrelated") {
		t.Fatal("review should contain only the question and task", w.notice)
	}
}
