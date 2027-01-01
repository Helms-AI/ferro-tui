package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestScopedTasksStayLocal(t *testing.T) {
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{{Title: "Build", Status: "Done"}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Desk", "desk"
	w, _ := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	keyboard(w, tcell.KeyF2)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
	for _, q := range []string{"Ask Codex about active tasks on Desk: What next?", "Ask agents about pending tasks: Review", "Ask agents about completed tasks on Desk then deploy: Ship", "Ask agents about completed tasks on Desk:"} {
		w.draft.set(q)
		if !w.localDashboardRequest(q) || !w.stageAgentQuestion(q) || w.notice == "" || w.menu != "" || w.confirm != nil || w.busy != "" || w.draft.text() != q {
			t.Fatalf("escaped local correction %q %q %q", q, w.menu, w.notice)
		}
		if strings.Contains(q, "active tasks") && !strings.Contains(strings.ToLower(w.notice), "active") {
			t.Fatal("expected scoped correction", w.notice)
		}
		w.notice = ""
	}
}
