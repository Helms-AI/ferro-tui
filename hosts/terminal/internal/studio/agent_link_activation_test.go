package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestAgentLinkActivation(t *testing.T) {
	for _, mode := range []string{"activity", "offline", "question", "stale"} {
		t.Run(mode, func(t *testing.T) {
			id := "agents.ask"
			if mode == "activity" {
				id = "agents.status"
			}
			m, err := mod.Dashboard("Review", []mod.Component{{Kind: "navigate", Value: id}})
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Review", "review"
			w, _ := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			if mode != "offline" {
				w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
			}
			w.draft.set("private draft")
			w.attachment = "private notes"
			w.query.set("private filter")
			w.history = []turn{{who: "You", body: "private question"}}
			screen := composerScreen(t, 40, 14)
			w.paint(screen)
			keyboard(w, tcell.KeyEnter)
			if w.confirm != nil || w.busy != "" || w.parallel.busy() || w.draft.text() != "private draft" {
				t.Fatal("unexpected action")
			}
			switch mode {
			case "activity":
				if w.menu != agentStatusMenu {
					t.Fatal("missing activity", w.notice)
				}
				w.paint(screen)
				if strings.Contains(screenText(screen), "private") {
					t.Fatal("leaked context")
				}
			case "offline":
				if w.menu != "" || !strings.Contains(w.notice, "No installed agents") {
					t.Fatal("missing guidance", w.notice)
				}
			default:
				if w.menu != "Ask agents" || w.query.text() != "" || w.parallel.form.context.body != "" {
					t.Fatal("expected blank question", w.menu, w.notice)
				}
				typeText(w, "Identify risks")
				keyboard(w, tcell.KeyEnter)
				if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, "Identify risks") || strings.Contains(w.question, "private") {
					t.Fatal("preview failed", w.notice)
				}
				if mode == "stale" {
					w.agents = nil
					typeText(w, "y")
					if !strings.Contains(w.notice, "Agents changed") {
						t.Fatal(w.notice)
					}
				} else {
					typeText(w, "n")
				}
				if w.draft.text() != "private draft" || w.attachment != "private notes" || w.parallel.busy() {
					t.Fatal("unexpected dispatch or lost draft")
				}
			}
		})
	}
}
