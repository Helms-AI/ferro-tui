package studio

import (
	"context"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestAgentMonitorLocalPreview(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.attachment = "private"
	w.draft.set("Build a Mod that monitors my running agents")
	w.submit()
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "Agent monitor" || b.request.Prompt != "" || w.attachment != "private" {
		t.Fatal("missing offline monitor", w.notice)
	}
	keyboard(w, tcell.KeyCtrlS)
	keyboard(w, tcell.KeyEnter)
	finishRevisionScan(t, w)
	if w.modNamed("agent-monitor") == nil || len(w.runs.latest) != 0 {
		t.Fatal(w.notice)
	}
	s := composerScreen(t, 130, 30)
	w.parallel.session("secret-agent").cancel = func() {}
	w.paint(s)
	if text := screenText(s); !strings.Contains(text, "1 active") || strings.Contains(text, "secret-agent") {
		t.Fatal("missing private aggregate", text)
	}
}
func TestAgentMonitorCountsRequests(t *testing.T) {
	w := fixture(t)
	w.busy = "tool"
	check := func(want string) {
		t.Helper()
		f := w.observe("agents.running")
		if f.at.IsZero() || f.value != want {
			t.Fatalf("got %q want %q", f.value, want)
		}
	}
	check("Idle")
	if w.parallel.threads != nil {
		t.Fatal("created session")
	}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	w.chat.ctx = ctx
	a := w.parallel.session("alpha")
	a.cancel = func() {}
	b := w.parallel.session("beta")
	b.cancel = func() {}
	check("3 active")
	b.stop()
	check("2 active · 1 stopping")
	stop()
	check("1 active · 2 stopping")
	w.chat.ctx = nil
	w.parallel.receive(agentEvent{id: "beta", done: true})
	a.stop()
	check("1 stopping")
	w.parallel.receive(agentEvent{id: "alpha", done: true})
	check("Idle")
}

func TestMonitorPreservesLocalWork(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	request := "Build a Mod that monitors my running agents"
	w.chat.queue = []followUp{{}}
	if !w.localDashboardRequest(request) || !w.modChat(request) || w.menu != "" || w.mods.builder.history.Revision() != 0 {
		t.Fatal("monitor consumed pending request")
	}
	if agentMonitorRequest.MatchString(request + " and run tests") {
		t.Fatal("compound request partially claimed")
	}
}
