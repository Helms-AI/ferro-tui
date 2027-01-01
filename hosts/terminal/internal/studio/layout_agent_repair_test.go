package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestChatLayoutAgentRepair(t *testing.T) {
	for _, mode := range []string{"save", "cancel", "changed", "bound"} {
		t.Run(mode, func(t *testing.T) {
			w := newPointerTest(t, "Chat").workspace
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
			const source = "Agent room"
			const target = "Agent room copy"
			w.prefs.Layouts[source] = node{Pane: "agent", Agent: "claude", state: &paneState{text: "private message"}}
			w.attachment = "private attachment"
			before := w.name
			const prompt = "Repair layout Agent room: Replace agent Claude Code with Codex"
			w.draft.set(prompt)
			w.submit()
			if !w.localDashboardRequest(prompt) || w.query.text() != target || w.input == nil || w.confirm != nil {
				t.Fatal("expected copy name", w.notice, w.menu)
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || !strings.Contains(w.question, target) || !strings.Contains(w.question, "Claude Code → Codex") || strings.Contains(w.question, "private") {
				t.Fatal(w.question, w.notice)
			}
			if mode == "changed" {
				w.agents = nil
			}
			if mode == "bound" {
				w.prefs.Panes = map[string]paneBinding{"agent": {Disabled: true}}
			}
			if mode == "cancel" {
				typeText(w, "n")
			} else {
				typeText(w, "y")
			}
			if w.name != before || w.prefs.Layouts[source].Agent != "claude" || w.attachment != "private attachment" || w.parallel.busy() || w.busy != "" {
				t.Fatal("changed source or launched agent")
			}
			if mode == "save" {
				p, err := loadSettings(w.config)
				if err != nil || p.Layouts[target].Agent != "codex" || w.draft.text() != "" {
					t.Fatal("no repaired copy", err, w.notice)
				}
			} else if _, ok := w.prefs.Layouts[target]; ok || w.draft.text() != prompt {
				t.Fatal("wrote or lost draft")
			}
		})
	}
}
