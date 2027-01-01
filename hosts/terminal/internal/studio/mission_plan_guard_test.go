package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestMissionPlanGuards(t *testing.T) {
	for _, mode := range []string{"roster changed", "unknown", "missing goal", "unavailable", "none installed", "busy recipient"} {
		t.Run(mode, func(t *testing.T) {
			w := newPointerTest(t, "Chat").workspace
			scriptedChat(t, w, "unexpected dispatch", false)
			w.agents = append(w.agents, agent.Provider{ID: "claude", Name: "Claude Code"})
			w.attachment = "private notes"
			w.history = []turn{{who: "You", body: "private history"}}
			calls := make(chan agent.Request, 3)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
				calls <- r
				emit("unexpected")
				return nil
			}
			t.Cleanup(w.parallel.stop)
			request := "Plan a mission: Ship offline search"
			switch mode {
			case "unknown":
				request = "Plan a mission with Codex and Unknown: Ship"
			case "missing goal":
				request = "Plan a mission:"
			case "unavailable":
				request = "Plan a mission with Codex and Claude Code: Ship"
				w.agents = w.agents[:1]
			case "none installed":
				w.agents = nil
			case "busy recipient":
				request = "Plan a mission with Codex and Claude Code: Ship"
				w.parallel.session("claude").cancel = func() {}
			}
			w.notice = ""
			w.draft.set(request)
			if !w.localDashboardRequest(request) {
				t.Error("mission request could escape local routing")
			}
			keyboard(w, tcell.KeyEnter)
			checkLocal := func() {
				t.Helper()
				if w.draft.text() != request || w.attachment != "private notes" || len(w.history) != 1 || w.history[0].body != "private history" || len(calls) != 0 || w.busy != "" || len(w.runs.latest) != 0 || len(w.chat.queue) != 0 || w.confirm != nil {
					t.Fatal("mission request dispatched or changed Chat", w.notice)
				}
			}
			checkLocal()
			if mode != "roster changed" {
				if w.menu != "" || w.notice == "" {
					t.Fatal("expected local correction", w.menu, w.notice)
				}
				return
			}
			if w.menu != "Ask agents" || !w.parallel.form.selected["codex"] || !w.parallel.form.selected["claude"] {
				t.Fatal("missing mission recipient review", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, "Ship offline search") || strings.Contains(w.question, "private") || len(calls) != 0 {
				t.Fatal("expected private-context-free approval before dispatch", w.notice)
			}
			w.agents = w.agents[:1]
			typeText(w, "y")
			finishSideRequests(t, w)
			checkLocal()
		})
	}
}
