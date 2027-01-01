package studio

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestAgentTaskDestinationFromComparison(t *testing.T) {
	existing := mod.TaskSnapshot{Title: "Review API", Status: "In progress"}
	m, err := mod.ProjectBoardWithTasks("Desk", []mod.TaskSnapshot{existing})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Desk", "desk"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.parallel.stop)
	t.Cleanup(w.mods.builder.stop)
	keyboard(w, tcell.KeyF2)
	entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}})
	w.prefs.Agent = "codex"
	screen := composerScreen(t, 180, 48)
	w.attachment = "private notes"
	w.history = []turn{{who: "You", body: "private history"}}
	w.paint(screen)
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
	w.paint(screen)
	text := screenText(screen)
	if len(calls) != 2 || len(w.frame.panes) != 2 || !strings.Contains(text, "Build local index") || !strings.Contains(text, "Design cache invalidation") {
		t.Fatal("expected two visible completed checklists", text)
	}
	keyboard(w, tcell.KeyCtrlP)
	const action = "Choose tasks from agents"
	typeText(w, action)
	if rows := w.options(); len(rows) != 1 || rows[0].label != action {
		t.Fatal("missing agent task picker command", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Agent tasks" || len(w.options()) != 3 || w.query.text() != "" {
		t.Fatal("expected three distinct agent tasks", w.menu, w.notice)
	}

	const title = "Design cache invalidation"
	typeText(w, title)
	keyboard(w, tcell.KeyCtrlT)
	checkMark := func() {
		t.Helper()
		if rows := w.options(); w.menu != planPickerMenu || w.query.text() != title || len(rows) != 1 || rows[0].label != "[x] "+title {
			t.Fatal("expected one filtered and marked task", w.menu, w.query.text(), w.notice)
		}
	}
	chooseBoard := func() {
		t.Helper()
		keyboard(w, tcell.KeyTab)
		if rows := w.options(); w.menu != boardChoiceMenu || len(rows) != 1 || rows[0].label != "Desk" || w.confirm != nil || !saved.Current() {
			t.Fatal("expected local destination picker for Desk", w.menu, w.notice)
		}
	}
	checkMark()
	chooseBoard()
	keyboard(w, tcell.KeyEscape)
	checkMark()
	chooseBoard()
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.original == nil || b.original.Path != saved.Path || b.history.Revision() != 2 || !saved.Current() {
		t.Fatal("expected unsaved revision of Desk", w.menu, w.notice)
	}
	board := b.preview.entry.Manifest
	rows, err := board.DashboardTasks()
	want := []mod.TaskSnapshot{existing, {Title: title, Status: "To do"}}
	if err != nil || !slices.Equal(rows, want) {
		t.Fatal("expected only the marked task appended to existing rows", rows, err)
	}
	raw, err := json.Marshal(board)
	for _, excluded := range []string{"codex", "claude", "verify offline results"} {
		if strings.Contains(strings.ToLower(string(raw)), excluded) {
			t.Fatalf("board contained %q", excluded)
		}
	}
	if err != nil || strings.Contains(string(raw), "private") || w.attachment != "private notes" || len(w.history) != 1 || w.history[0].body != "private history" || len(calls) != 2 || w.parallel.busy() || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
		t.Fatal("board preview changed private context or dispatched extra work", w.notice)
	}

	keyboard(w, tcell.KeyCtrlZ)
	if !reflect.DeepEqual(b.preview.entry.View, saved.View) || !saved.Current() || len(calls) != 2 || w.confirm != nil {
		t.Fatal("one undo should restore the original board without writing")
	}
}
