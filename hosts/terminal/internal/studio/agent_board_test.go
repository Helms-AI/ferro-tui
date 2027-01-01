package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestAgentBoardCommand(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.layout, w.focus = node{Pane: "agent", Agent: "codex"}, 0
	s := w.parallel.session("codex")
	s.history = []turn{{who: "You", body: "Plan"}, {who: "Codex", body: "- [x] Review API\n- [ ] Confirm fix", report: &requestReport{side: true, state: requestComplete}}}
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Create board from checklist")
	if len(w.options()) != 1 {
		t.Fatal("missing comparison checklist command")
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || w.draft.text() != "private draft" {
		t.Fatal(w.menu, w.notice)
	}
	rows, err := w.mods.builder.preview.entry.Manifest.DashboardTasks()
	if err != nil || len(rows) != 2 || rows[0].Title != "Review API" || rows[0].Status != "Done" || rows[1].Status != "To do" {
		t.Fatal(rows, err)
	}
}
