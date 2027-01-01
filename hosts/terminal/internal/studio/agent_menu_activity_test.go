package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestAgentMenuActivity(t *testing.T) {
	w := fixture(t)
	w.layout = node{Split: "row", Ratio: 50, A: &node{Pane: "chat"}, B: &node{Pane: "agent", Agent: "codex"}}
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.parallel.stream = func(context.Context, agent.Request, func(string)) error {
		t.Error("agent status launched a request")
		return nil
	}
	keyboard(w, tcell.KeyF8)
	check := func(want string) option {
		t.Helper()
		var codex option
		var other string
		for _, row := range w.options() {
			if strings.Contains(row.label+row.detail, "private") {
				t.Fatal("menu exposed conversation data")
			}
			switch row.label {
			case "Codex":
				codex = row
			case "Claude Code":
				other = row.detail
			}
		}
		if codex.detail != want || other != "Open beside" {
			t.Errorf("got %q, %q, want %q and Open beside", codex.detail, other, want)
		}
		return codex
	}
	check("Focus")
	if w.parallel.threads != nil {
		t.Fatal("status created a session")
	}
	s := w.parallel.session("codex")
	s.request.text = "private prompt"
	s.live.WriteString("private output")
	s.cancel = func() {}
	for phase, want := range map[agent.Activity]string{
		agent.Working: "Working", agent.Searching: "Searching", agent.Reading: "Reading files", agent.UsingTool: "Using a tool", agent.Responding: "Responding",
	} {
		w.parallel.receive(agentEvent{id: "codex", progress: &agentProgress{phase: phase}})
		check(want)
	}
	s.stop()
	row := check("Stopping")
	if len(w.parallel.threads) != 1 || w.focus != 0 || s.request.text != "private prompt" || s.live.String() != "private output" {
		t.Fatal("status changed session or focus")
	}
	row.choose()
	if w.menu != "" || w.focus != 1 || len(w.layout.leaves()) != 2 {
		t.Fatal("expected focus on existing agent pane")
	}
	w.parallel.receive(agentEvent{id: "codex", done: true})
	keyboard(w, tcell.KeyF8)
	check("Focus")
}
