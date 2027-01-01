package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestMissionEditorShowsWholeBrief(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	t.Cleanup(w.parallel.stop)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	p.screen.SetSize(100, 30)
	p.paint(p.screen)
	const objective = "Ship offline search"
	w.draft.set("Plan a mission with Codex and Claude Code: " + objective)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Ask agents" || w.confirm != nil {
		t.Fatal("expected mission editor", w.menu, w.notice)
	}
	prompt := w.query.text()
	p.paint(p.screen)
	text := screenText(p.screen)
	for _, part := range []string{"[x] Codex", "[x] Claude Code", "Plan only.", "Markdown checklist", "- [ ]", objective, "Enter Preview"} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %q in the 100x30 mission editor\n%s", part, text)
			break
		}
	}
	for _, choice := range []int{1, 2, 0} {
		keyboard(w, tcell.KeyTab)
		if w.choice != choice || w.query.text() != prompt || !w.parallel.form.selected["codex"] || !w.parallel.form.selected["claude"] || w.confirm != nil {
			t.Fatal("Tab changed the brief or recipients", w.choice, w.notice)
		}
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.approval != sendApproval || w.parallel.busy() || len(w.history) != 0 {
		t.Fatal("missing separate approval", w.notice)
	}
	for _, part := range []string{"Codex", "Claude Code", "Plan only.", "- [ ]", objective} {
		if !strings.Contains(w.question, part) {
			t.Errorf("missing %q from approval", part)
		}
	}
	keyboard(w, tcell.KeyEscape)
	if w.confirm != nil || w.menu != "Ask agents" || w.query.text() != prompt || w.parallel.busy() {
		t.Fatal("cancel did not restore the unsent brief")
	}
}
