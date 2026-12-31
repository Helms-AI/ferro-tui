package studio

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func finishSideRequests(t *testing.T, w *workspace) {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for w.parallel.busy() {
		select {
		case event := <-w.parallel.events:
			w.parallel.receive(event)
		case <-timer.C:
			t.Fatal("request did not finish")
		}
	}
}

func TestAskSelectedDiagnostic(t *testing.T) {
	p := errorsPane(t)
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}, {ID: "ollama", Name: "Ollama"}}
	w.draft.set("chat draft")
	w.attachmentName, w.attachment = "private", "unrelated"
	for _, a := range w.agents {
		s := w.parallel.session(a.ID)
		s.draft.set("draft " + a.ID)
		s.history = []turn{{who: "You", body: "private thread"}}
	}
	defer w.parallel.stop()
	requests := make(chan agent.Request, 3)
	w.parallel.stream = func(ctx context.Context, req agent.Request, emit func(string)) error {
		requests <- req
		if req.Provider.ID == "claude" {
			<-ctx.Done()
			return ctx.Err()
		}
		emit("Codex answered")
		return nil
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyCtrlK)
	if w.menu != "Ask agents" {
		t.Fatal("missing shared prompt")
	}
	typeText(w, "How to fix?")
	keyboard(w, tcell.KeyBacktab) // context
	keyboard(w, tcell.KeyBacktab) // third agent
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	if w.confirm == nil || w.parallel.busy() || !strings.Contains(w.question, "Codex, Claude Code") || !strings.Contains(w.question, "main.ferro:3:4") || !strings.Contains(w.question, "Unknown function") || !strings.Contains(w.question, "How to fix?") {
		t.Fatal("missing preview", w.question)
	}
	for _, s := range []string{"Ollama", "private", "draft", "Bad declaration", "unrelated", "Complete report"} {
		if strings.Contains(w.question, s) {
			t.Fatal("leaked context", s)
		}
	}
	typeText(w, "n")
	if w.parallel.busy() || w.query.text() != "How to fix?" {
		t.Fatal("cancel sent request or lost question")
	}
	keyboard(w, tcell.KeyEnter)
	preview := w.question
	w.setDiagnostics(nil)
	typeText(w, "y")
	if len(w.layout.leaves()) != 2 || w.active().Agent != "codex" || w.parallel.session("ollama").cancel != nil {
		t.Fatal("wrong selection")
	}
	var sent string
	for range 2 {
		select {
		case request := <-requests:
			if !strings.Contains(preview, request.Prompt) || sent != "" && request.Prompt != sent || request.Provider.ID == "ollama" {
				t.Fatal("prompt differs", request)
			}
			sent = request.Prompt
		case <-time.After(2 * time.Second):
			t.Fatal("missing concurrent request")
		}
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyEscape)
	finishSideRequests(t, w)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Codex answered") || !strings.Contains(screenText(p.screen), "Incomplete") {
		t.Fatal("wrong outcomes", screenText(p.screen))
	}
	if w.draft.text() != "chat draft" || w.attachment != "unrelated" {
		t.Fatal("overwrote Chat")
	}
	for _, a := range w.agents {
		if w.parallel.session(a.ID).draft.text() != "draft "+a.ID {
			t.Fatal("overwrote draft", a.ID)
		}
	}
	keyboard(w, tcell.KeyCtrlY)
	if w.confirm == nil {
		t.Fatal("must ask before replacing draft")
	}
	typeText(w, "y")
	if w.parallel.session("claude").draft.text() != "How to fix?" || w.parallel.busy() {
		t.Fatal("retry not staged")
	}
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		requests <- r
		emit("ok")
		return nil
	}
	keyboard(w, tcell.KeyEnter)
	finishSideRequests(t, w)
	if r := <-requests; r.Prompt != sent {
		t.Fatalf("retry lost snapshot: %s", r.Prompt)
	}
}

func TestStageOnlyCompleteAnswer(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.files = []string{"wrong.ferro"}
	w.source = "wrong"
	keyboard(w, tcell.KeyCtrlG)
	if w.active().Pane != "agent" || w.attachment != "" || w.notice == "" {
		t.Fatal("agent must not fall back to selected file", w.attachment)
	}
	const answer = "\x60\x60\x60ferro-action\ncheck\n\x60\x60\x60"
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error { emit(answer); return nil }
	keyboard(w, tcell.KeyTab)
	typeText(w, "review")
	keyboard(w, tcell.KeyEnter)
	finishSideRequests(t, w)
	w.draft.set("my draft")
	w.attachmentName, w.attachment = "existing", "retain"
	keyboard(w, tcell.KeyCtrlG)
	if w.confirm == nil || w.attachment != "retain" {
		t.Fatal("missing replacement check")
	}
	typeText(w, "n")
	keyboard(w, tcell.KeyCtrlG)
	typeText(w, "y")
	if w.active().Pane != "chat" || w.attachment != answer || w.attachmentName != "Claude Code answer" || w.busy != "" || w.proposal.kind != "" || w.draft.text() != "my draft" || len(w.history) > 0 {
		t.Fatal("handoff must be labeled and inert", w.notice)
	}
	keyboard(w, tcell.KeyF8)
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "ferro-action") {
		t.Fatal("lost comparison")
	}
}

func TestSideInterruptedReply(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error {
		emit("partial reply")
		return errors.New("bad stream")
	}
	typeText(w, "try again")
	keyboard(w, tcell.KeyEnter)
	finishSideRequests(t, w)
	p.paint(p.screen)
	shown := screenText(p.screen)
	if !strings.Contains(shown, "partial reply") || !strings.Contains(shown, "Incomplete") || !strings.Contains(shown, "bad stream") {
		t.Fatal("lost incomplete reply")
	}
	keyboard(w, tcell.KeyCtrlG)
	if w.active().Pane != "agent" || w.attachment != "" {
		t.Fatal("partial answer was staged")
	}
	keyboard(w, tcell.KeyCtrlY)
	if w.parallel.session("codex").draft.text() != "try again" || w.parallel.busy() {
		t.Fatal("missing restored message")
	}
	requests := make(chan agent.Request, 1)
	w.parallel.stream = func(_ context.Context, req agent.Request, emit func(string)) error {
		requests <- req
		emit("ok")
		return nil
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "fresh")
	keyboard(w, tcell.KeyEnter)
	finishSideRequests(t, w)
	if req := <-requests; strings.Contains(req.Prompt, "partial reply") || strings.Contains(req.Prompt, "try again") {
		t.Fatal("failed turn in history")
	}
}

func TestInterruptedSideTranscriptSurvivesRetry(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error {
		emit("only a fragment")
		return errors.New("Connection lost")
	}
	typeText(w, "  pending question  ")
	keyboard(w, tcell.KeyEnter)
	finishSideRequests(t, w)
	keyboard(w, tcell.KeyCtrlY)
	if got := w.parallel.session("codex").draft.text(); got != "  pending question  " {
		t.Errorf("restore changed draft %q", got)
	}
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error { emit("full response"); return nil }
	keyboard(w, tcell.KeyEnter)
	finishSideRequests(t, w)
	p.paint(p.screen)
	text := screenText(p.screen)
	if !strings.Contains(text, "only a fragment") || !strings.Contains(text, "Incomplete") || !strings.Contains(text, "full response") {
		t.Error("retry erased the interrupted exchange")
	}
}
func TestAskRecipientsAndContextAtMinimumSize(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.open("Chat")
	w.draft.set("multi\nline question")
	w.attachmentName, w.attachment = "report", "takes privacy seriously"
	p.screen.SetSize(40, 14)
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Ask selected agents")
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	shown := screenText(p.screen)
	if !strings.Contains(shown, "[x] report") || !strings.Contains(shown, "line question") || !strings.Contains(shown, "Enter Preview") {
		t.Fatal("missing choices", shown)
	}
	keyboard(w, tcell.KeyBacktab)
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || strings.Contains(w.question, w.attachment) || !strings.Contains(w.question, w.draft.text()) {
		t.Fatal("context removal", w.question)
	}
	w.pasting = true
	typeText(w, "y")
	w.pasting = false
	if w.confirm == nil || w.parallel.busy() {
		t.Fatal("paste sent a request")
	}
	typeText(w, "n")
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyTab)
	typeText(w, " ")
	keyboard(w, tcell.KeyTab)
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || !strings.Contains(w.notice, "Select") {
		t.Fatal("accepted empty selection")
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != "multi\nline question" || w.attachment != "takes privacy seriously" {
		t.Fatal("discarded original draft")
	}
}
func TestAskBusyAgentAndConcurrentApproval(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.parallel.session("codex").cancel = func() {}
	keyboard(w, tcell.KeyCtrlK)
	typeText(w, "compare")
	keyboard(w, tcell.KeyTab)
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || !strings.Contains(w.notice, "working") {
		t.Fatal("busy agent included")
	}
	w.ask("Replace current proposal?", func() {})
	p.paint(p.screen)
	if strings.Contains(screenText(p.screen), "y Send") {
		t.Fatal("unrelated approval shown as a send")
	}
}
func TestChatDestinationVisibleWhileEditing(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.prefs.Agent = "codex"
	w.parallel.session("claude").history = []turn{{who: "Claude Code", body: "only advice"}}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyCtrlG)
	typeText(w, "implement")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Claude Code answer → Codex") {
		t.Fatal("missing destination label after typing")
	}
}

func TestSharedQuestionFollowsPreviewWidth(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error { emit("answer"); return nil }
	keyboard(w, tcell.KeyCtrlK)
	typeText(w, "compare")
	keyboard(w, tcell.KeyEnter)
	p.screen.SetSize(158, 38)
	p.paint(p.screen)
	typeText(w, "y")
	finishSideRequests(t, w)
	p.paint(p.screen)
	if w.layout.Split != "row" || len(w.frame.panes) != 2 || w.frame.panes[0].y != w.frame.panes[1].y {
		t.Fatal("preview discarded terminal size, expected side-by-side comparison")
	}
}
