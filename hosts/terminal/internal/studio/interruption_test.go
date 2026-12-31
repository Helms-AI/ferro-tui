package studio

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestCanceledChatFreezesLastVisibleText(t *testing.T) {
	w := requestFixture(t, "codex")
	w.history = []turn{{who: "You", body: "Draft"}}
	w.chat.ctx = w.begin("Codex")
	w.chat.inFlight = &chatAttempt{draft: "Draft"}
	w.receive(update{providerProgress: &agentProgress{details: agent.Details{ProviderID: "codex", Model: "first"}, phase: agent.Reading}})
	w.receive(update{chunk: "  visible\n"})
	keyboard(w, tcell.KeyEscape)
	w.receive(update{providerProgress: &agentProgress{details: agent.Details{ProviderID: "codex", Model: "later"}, phase: agent.Searching}})
	w.receive(update{chunk: "late text"})
	if w.live.String() != "  visible\n" || w.activity != agent.Reading || w.details.Model != "first" {
		t.Error("buffered updates changed canceled reply")
	}
	w.receive(update{chunk: publicAction, done: true})
	w.receive(update{chunk: "orphan"})
	if w.busy != "" || w.live.Len() != 0 || len(w.history) != 2 || w.history[1].body != "  visible\n" || !w.history[0].incomplete || !w.history[1].incomplete || w.history[1].report.state != requestCanceled || w.proposal.kind != "" {
		t.Fatal("late text or action survived cancellation")
	}
	typeText(w, "draft")
	s := composerScreen(t, 92, 28)
	w.paint(s)
	text := screenText(s)
	if !strings.Contains(text, "Canceled") || !strings.Contains(text, "Ctrl+Y Restore") || strings.Contains(w.prompt("again"), "visible") {
		t.Fatal("lost cancellation feedback or forwarded canceled text")
	}
}

func TestCanceledSideFreezesLastVisibleText(t *testing.T) {
	p := comparison(t)
	s := p.parallel.session("codex")
	_, s.cancel = context.WithCancel(context.Background())
	s.request = sideRequest{text: "Draft"}
	p.parallel.receive(agentEvent{id: "codex", progress: &agentProgress{details: agent.Details{ProviderID: "codex", Model: "first"}, phase: agent.Reading}})
	p.parallel.receive(agentEvent{id: "codex", chunk: "  visible\n"})
	keyboard(p.workspace, tcell.KeyEscape)
	p.parallel.receive(agentEvent{id: "codex", progress: &agentProgress{details: agent.Details{ProviderID: "codex", Model: "later"}, phase: agent.Searching}})
	p.parallel.receive(agentEvent{id: "codex", chunk: "late text"})
	p.parallel.receive(agentEvent{id: "codex", done: true, err: errors.New("late failure")})
	if len(s.history) != 2 || s.history[1].body != "  visible\n" || s.activity != agent.Reading || s.details.Model != "first" || s.history[1].report.state != requestCanceled {
		t.Fatal("cancellation mutated reply or report")
	}
	typeText(p.workspace, "next")
	p.paint(p.screen)
	text := screenText(p.screen)
	if !strings.Contains(text, "Canceled") || !strings.Contains(text, "Ctrl+Y Restore") || strings.Contains(text, "late failure") || strings.Contains((sideRequest{text: "retry"}).prompt(s.history), "visible") {
		t.Fatal("wrong cancellation signals")
	}
}

func TestInterruptedTurnRetainsSafeReasonAfterTyping(t *testing.T) {
	for _, test := range []struct {
		name  string
		err   error
		label string
	}{
		{"deadline", context.DeadlineExceeded, "Timed out"},
		{"cancel", context.Canceled, "Canceled"},
		{"unknown", errors.New("private detail: do not display"), "Agent failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := requestFixture(t, "codex")
			reportedTurn(t, w, agent.Details{ProviderID: "codex"}, test.err)
			s := composerScreen(t, 98, 34)
			w.paint(s)
			if strings.Contains(screenText(s), "private detail") {
				t.Error("error data leaked into chat")
			}
			typeText(w, "another draft")
			w.paint(s)
			text := screenText(s)
			if !strings.Contains(text, "Incomplete") || strings.Count(text, test.label) != 1 || !strings.Contains(text, "Ctrl+Y Restore") {
				t.Error("no persistent failure and recovery hint after typing")
			}
			reportedTurn(t, w, agent.Details{ProviderID: "codex"}, nil)
			w.paint(s)
			text = screenText(s)
			if strings.Count(text, test.label) != 1 || strings.Contains(text, "Ctrl+Y Restore") {
				t.Fatal("lost historical reason or offered stale restore")
			}
		})
	}
}

func TestInterruptedTurnHandlesRateLimit(t *testing.T) {
	w := requestFixture(t, "codex")
	w.agents = []agent.Provider{activityProvider(t, "codex", `{"type":"error","status_code":429,"message":"private"}`)}
	typeText(w, "read")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	typeText(w, "follow up")
	s := composerScreen(t, 119, 27)
	w.paint(s)
	shown := screenText(s)
	if !strings.Contains(shown, "Rate limited") || !strings.Contains(shown, "retry") || strings.Contains(shown, "private") {
		t.Fatal("missing safe rate-limit guidance")
	}
}

func TestInterruptedSideKeepsReasonOutOfBody(t *testing.T) {
	p := comparison(t)
	p.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error {
		emit("partial\n")
		return errors.New("private detail: do not display")
	}
	typeText(p.workspace, "read")
	keyboard(p.workspace, tcell.KeyEnter)
	finishSideRequests(t, p.workspace)
	typeText(p.workspace, "more")
	p.paint(p.screen)
	shown := screenText(p.screen)
	if strings.Contains(shown, "private detail") || !strings.Contains(shown, "Agent failed") || p.parallel.session("codex").history[1].body != "partial\n" {
		t.Fatal("failure details leaked into side answer")
	}
}

func TestInterruptedSideWrappedFailureOmitsPrivateDiagnostic(t *testing.T) {
	p := comparison(t)
	provider := activityProvider(t, "codex", `{"type":"error","status_code":429,"message":"private"}`)
	p.parallel.stream = func(ctx context.Context, req agent.Request, emit func(string)) error {
		req.Provider = provider
		return errors.Join(errors.New("private context"), agent.Stream(ctx, req, emit))
	}
	typeText(p.workspace, "read")
	keyboard(p.workspace, tcell.KeyEnter)
	finishSideRequests(t, p.workspace)
	p.paint(p.screen)
	shown := screenText(p.screen)
	if !strings.Contains(shown, "Rate limited") || strings.Contains(shown, "private") {
		t.Fatal("wrapped failure lost its safe hint")
	}
}
