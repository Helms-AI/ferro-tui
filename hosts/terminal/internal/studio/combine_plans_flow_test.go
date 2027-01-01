package studio

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestCombineAgentChecklistsFromMission(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	t.Cleanup(w.parallel.stop)
	t.Cleanup(w.mods.builder.stop)
	w.prefs.ModDirectory = t.TempDir()
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.attachment = "private notes"
	w.history = []turn{{who: "You", body: "private history"}}
	p.screen.SetSize(180, 48)
	p.paint(p.screen)
	calls := make(chan agent.Request, 4)
	replies := map[string]string{
		"codex":  "- [ ] Build local index\n- [ ] Verify offline results",
		"claude": "- [ ] Design cache invalidation\n- [ ] Verify offline results",
	}
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		calls <- r
		emit(replies[r.Provider.ID])
		return nil
	}
	w.draft.set("Plan a mission with Codex and Claude Code: Ship offline search")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Ask agents" {
		t.Fatal("expected mission editor", w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || len(calls) != 0 || strings.Contains(w.question, "private") {
		t.Fatal("missing single local approval", w.notice)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	p.paint(p.screen)
	text := screenText(p.screen)
	if len(calls) != 2 || len(w.frame.panes) != 2 || !strings.Contains(text, "Build local index") || !strings.Contains(text, "Design cache invalidation") {
		t.Fatal("expected two visible completed checklists", text)
	}
	keyboard(w, tcell.KeyCtrlP)
	const action = "Combine agent checklists"
	typeText(w, action)
	if rows := w.options(); len(rows) != 1 || rows[0].label != action {
		t.Fatal("missing combined checklist command", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 {
		t.Fatal("expected one new local board", w.menu, w.notice)
	}
	board := b.preview.entry.Manifest
	rows, err := board.DashboardTasks()
	want := []mod.TaskSnapshot{{Title: "Build local index", Status: "To do"}, {Title: "Verify offline results", Status: "To do"}, {Title: "Design cache invalidation", Status: "To do"}}
	if err != nil || !slices.Equal(rows, want) {
		t.Fatal("expected distinct tasks in recipient order", rows, err)
	}
	raw, err := json.Marshal(board)
	if err != nil || strings.Contains(string(raw), "private") || w.attachment != "private notes" || len(w.history) != 1 || w.history[0].body != "private history" || len(calls) != 2 || w.parallel.busy() || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("board preview changed private context or dispatched extra work", w.notice)
	}
	if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
		t.Fatal("board preview registered or wrote a Mod", err)
	}
}
