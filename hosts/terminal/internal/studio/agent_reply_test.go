package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func TestSelectedAgentReply(t *testing.T) {
	w := comparison(t).workspace
	n := w.active()
	s := w.parallel.session(n.Agent)
	s.history = []turn{{who: "You", body: "Old"}, {who: agentLabel(n.Agent), body: "Earlier"}}
	s.start = len(s.history)
	s.request = sideRequest{text: "Latest"}
	s.cancel = func() {}
	s.details = agent.Details{ProviderID: n.Agent}
	w.parallel.receive(agentEvent{id: n.Agent, chunk: "  New reply\n"})
	w.parallel.receive(agentEvent{id: n.Agent, done: true})
	want := agentReply{pane: n, thread: s, id: n.Agent, n: 4, start: 2, question: "Latest", author: agentLabel(n.Agent), body: "  New reply\n"}
	got, ok := w.selectedAgentReply()
	if !ok || got != want {
		t.Fatal("lost completed side exchange or identity")
	}
	s.history[2].body = "Other question"
	if again, ok := w.selectedAgentReply(); !ok || again == got {
		t.Fatal("same-length history change ignored")
	}
	w.focus = 1
	if _, ok := w.selectedAgentReply(); ok {
		t.Fatal("reused a different agent's answer")
	}
}

func TestSelectedAgentReplyGuards(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "agent", Agent: "claude"}
	w.focus = 0
	w.notice = "keep"
	if _, ok := w.selectedAgentReply(); ok || w.parallel.threads != nil || w.parallel.events != nil || w.active().state != nil || w.notice != "keep" {
		t.Fatal("side effects while checking an empty pane")
	}
	for _, mode := range []string{"draft", "cancel", "stopped", "failed", "retry", "prior", "partial", "invalid start", "wrong user", "wrong agent", "empty question", "empty answer", "question interrupted", "answer interrupted", "failed report", "canceled report", "primary report", "wrong provider", "disabled", "bound", "chat"} {
		t.Run(mode, func(t *testing.T) {
			w.layout = node{Pane: "agent", Agent: "claude"}
			w.prefs.Panes = map[string]paneBinding{}
			s := &agentThread{history: []turn{{who: "You", body: "First"}, {who: "Claude Code", body: "First answer"}, {who: "You", body: "Next"}, {who: "Claude Code", body: "Next answer"}}}
			w.parallel.threads = map[string]*agentThread{"claude": s}
			if got, ok := w.selectedAgentReply(); !ok || got.body != "Next answer" {
				t.Fatal("missing latest pair")
			}
			switch mode {
			case "draft":
				s.draft.set(" ")
			case "cancel":
				s.cancel = func() {}
			case "stopped":
				s.stopped = true
			case "failed":
				s.failed = &sideRequest{}
			case "retry":
				s.retry = &sideRequest{}
			case "prior":
				s.start = 4
			case "partial":
				s.start = 3
			case "invalid start":
				s.start = -1
			case "wrong user":
				s.history[2].who = "Codex"
			case "wrong agent":
				s.history[3].who = "Codex"
			case "empty question":
				s.history[2].body = " "
			case "empty answer":
				s.history[3].body = " "
			case "question interrupted":
				s.history[2].incomplete = true
			case "answer interrupted":
				s.history[3].incomplete = true
			case "failed report":
				s.history[3].report = &requestReport{side: true, state: requestFailed}
			case "canceled report":
				s.history[3].report = &requestReport{side: true, state: requestCanceled}
			case "primary report":
				s.history[3].report = &requestReport{state: requestComplete}
			case "wrong provider":
				s.history[3].report = &requestReport{side: true, state: requestComplete, details: agent.Details{ProviderID: "codex"}}
			case "disabled":
				w.prefs.Panes["agent"] = paneBinding{Disabled: true}
			case "bound":
				w.prefs.Panes["agent"] = paneBinding{Dashboard: "project"}
			case "chat":
				w.layout = node{Pane: "chat"}
			}
			if got, ok := w.selectedAgentReply(); ok || got != (agentReply{}) {
				t.Fatal("exposed stale or unavailable reply")
			}
		})
	}
}
