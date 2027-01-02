package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestAskNamedAgentsFromChat(t *testing.T) {
	for _, mode := range []string{"send", "cancel", "unknown", "draft", "working", "no question", "provider changed"} {
		t.Run(mode, func(t *testing.T) {
			w := newPointerTest(t, "Chat").workspace
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}, {ID: "ollama", Name: "Ollama"}}
			w.attachmentName, w.attachment = "Private note", "private context"
			w.history = []turn{{who: "You", body: "private history"}}
			calls := make(chan agent.Request, 4)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
				calls <- r
				emit("answer")
				return nil
			}
			defer w.parallel.stop()
			const q = "Compare the failure modes."
			request := "Ask Codex and Claude Code: " + q
			switch mode {
			case "unknown":
				request = "Ask Codex and Missing: " + q
			case "no question":
				request = "Ask agents:"
			case "working":
				w.parallel.session("claude").cancel = func() {}
			}
			w.draft.set(request)
			w.submit()
			if !w.localDashboardRequest(request) || len(calls) != 0 || w.confirm != nil || w.draft.text() != request || len(w.history) != 1 {
				t.Fatal("unreviewed request", w.notice)
			}
			if mode == "unknown" || mode == "no question" || mode == "working" {
				if w.menu != "" || w.notice == "" {
					t.Fatal(w.menu, w.notice)
				}
				return
			}
			f := w.parallel.form
			if w.menu != "Ask agents" || w.query.text() != q || f.include || !f.selected["codex"] || !f.selected["claude"] || f.selected["ollama"] {
				t.Fatal(w.menu, w.query.text(), w.notice)
			}
			if mode == "cancel" {
				keyboard(w, tcell.KeyEscape)
				if w.draft.text() != request {
					t.Fatal("lost request")
				}
				return
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, q) || strings.Contains(w.question, "private") || len(calls) != 0 {
				t.Fatal(w.question)
			}
			if mode == "draft" {
				w.draft.set("new draft")
			}
			if mode == "provider changed" {
				w.agents = w.agents[:1]
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			if mode == "provider changed" {
				if len(calls) != 0 || w.draft.text() != request {
					t.Fatal("stale recipients")
				}
				return
			}
			if len(calls) != 2 || w.attachment != "private context" || mode == "draft" && w.draft.text() != "new draft" || mode == "send" && w.draft.text() != "" {
				t.Fatal("lost context or wrong recipients", len(calls), w.draft.text())
			}
			for len(calls) > 0 {
				r := <-calls
				if strings.Contains(r.Prompt, "private") || !strings.Contains(r.Prompt, q) || r.Provider.ID == "ollama" {
					t.Fatal("bad routing")
				}
			}
		})
	}
}
