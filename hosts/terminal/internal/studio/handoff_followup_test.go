package studio

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestChatHandoffFollowUpReviewAndVerification(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	keyboard(w, tcell.KeyTab)
	main := filepath.Join(w.dir, "main.ferro")
	if err := os.WriteFile(main, []byte(initialText), 0600); err != nil {
		t.Fatal(err)
	}
	w.setDiagnostics(nil)
	keyboard(w, tcell.KeyCtrlG)
	keyboard(w, tcell.KeyDown)
	typeText(w, " ") // omit original question
	keyboard(w, tcell.KeyEnter)
	approved := w.attachment
	if !strings.Contains(approved, "Unknown function") || !strings.Contains(approved, "Advice from Claude Code") {
		t.Fatal("handoff not staged", approved)
	}
	w.prefs.Mode = "Auto edit"
	scriptedChat(t, w, "The change addresses that error.", false)
	typeText(w, "Explain the suggestion.")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	const followUp = "Propose that change."
	prompt := w.prompt(followUp)
	if strings.Count(prompt, approved) != 1 || strings.Contains(prompt, "missing()") || strings.Contains(prompt, "How do I fix it?") {
		t.Error("follow-up lost the approved selection", prompt)
	}
	scriptedChat(t, w, proposedText, false)
	typeText(w, followUp)
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, true)
	keyboard(w, tcell.KeyCtrlY)
	if w.attachment != approved || w.draft.text() != followUp || w.prompt(followUp) != prompt {
		t.Error("retry changed the approved request", w.attachment)
	}
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	checkFile(t, main, initialText)
	if w.edits.pending == nil {
		t.Fatal("follow-up bypassed review", w.notice)
	}
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("no edit confirmation")
	}
	typeText(w, "y")
	checkFile(t, main, "// extra\n"+strings.ReplaceAll(initialText, "old", "new"))
	w.bin = t.TempDir()
	check := func(output, verdict string) {
		t.Helper()
		program := "#!/bin/sh\necho '" + output + "'\n"
		if err := os.WriteFile(filepath.Join(w.bin, "ferro"), []byte(program), 0700); err != nil {
			t.Fatal(err)
		}
		keyboard(w, tcell.KeyCtrlT)
		finishChat(t, w, false)
		if !strings.Contains(w.notice, verdict) {
			t.Fatal("verification lost the original diagnostic", w.notice)
		}
	}
	check(`{"ok":true,"diagnostics":[]}`, "cleared")
	w.undoSource()
	typeText(w, "y")
	checkFile(t, main, initialText)
	check(`{"ok":false,"diagnostics":[{"file":"main.ferro","line":3,"col":4,"message":"Unknown function"}]}`, "remains")
}

func TestSideFollowUpSharesOnlyApprovedContext(t *testing.T) {
	for _, source := range []bool{false, true} {
		p := diagnosticComparison(t)
		w := p.workspace
		if source {
			keyboard(w, tcell.KeyTab)
			typeText(w, " ")
		}
		keyboard(w, tcell.KeyEnter)
		typeText(w, "y")
		finishSideRequests(t, w)
		keyboard(w, tcell.KeyCtrlG)
		if w.menu != "Stage in Chat" {
			t.Fatal("expected diagnostic preview")
		}
		keyboard(w, tcell.KeyEscape)
		requests := make(chan string, 2)
		w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
			requests <- r.Prompt
			emit("Partial")
			return errors.New("try again")
		}
		typeText(w, "Which line should I change?")
		keyboard(w, tcell.KeyEnter)
		finishSideRequests(t, w)
		prompt := <-requests
		if !strings.Contains(prompt, "Unknown function") || strings.Contains(prompt, "missing()") != source || strings.Contains(prompt, "Claude Code") {
			t.Error("wrong follow-up context", prompt)
		}
		if source {
			keyboard(w, tcell.KeyEscape) // retry must restore its own snapshot
		}
		keyboard(w, tcell.KeyCtrlY)
		w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
			requests <- r.Prompt
			emit("Change line three.")
			return nil
		}
		keyboard(w, tcell.KeyEnter)
		finishSideRequests(t, w)
		if retry := <-requests; retry != prompt {
			t.Error("retry changed follow-up context", retry)
		}
		keyboard(w, tcell.KeyCtrlG)
		if w.menu != "Stage in Chat" {
			t.Error("Ctrl+G skipped the diagnostic handoff after a follow-up")
			continue
		}
		keyboard(w, tcell.KeyEnter)
		for _, part := range []string{"Change line three.", "How do I fix it?", "Unknown function"} {
			if !strings.Contains(w.attachment, part) {
				t.Error("missing handoff part", part, w.attachment)
			}
		}
		if strings.Contains(w.attachment, "missing()") || strings.Contains(w.attachment, "Partial") {
			t.Error("staging must require its own source opt-in", w.attachment)
		}
	}
}

func TestSideFollowUpIsolatedAfterNewComparison(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	keyboard(w, tcell.KeyCtrlK)
	typeText(w, "Please review a separate issue")
	keyboard(w, tcell.KeyEnter)
	if strings.Contains(w.question, "How do I fix it?") {
		t.Fatal("comparison not isolated")
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	requests := make(chan string, 1)
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		requests <- r.Prompt
		emit("Done.")
		return nil
	}
	for range 15 { // cross the transcript retention boundary
		typeText(w, "Explain your answer")
		keyboard(w, tcell.KeyEnter)
		finishSideRequests(t, w)
		req := <-requests
		if strings.Contains(req, "How do I fix it?") || strings.Contains(req, "Unknown function") || !strings.Contains(req, "Please review a separate issue") {
			t.Fatal("follow-up mixed or dropped comparisons", req)
		}
	}
}

func TestChatHandoffDetachKeepsReviewUntilNewConversation(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	keyboard(w, tcell.KeyCtrlG)
	for range 3 {
		typeText(w, " ")
		keyboard(w, tcell.KeyDown)
	}
	typeText(w, " ") // share the source alone
	keyboard(w, tcell.KeyEnter)
	w.prefs.Mode = "Auto edit"
	scriptedChat(t, w, "I can explain that.", false)
	typeText(w, "Why?")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	p.screen.SetSize(150, 30)
	p.paint(p.screen)
	if shown := screenText(p.screen); !strings.Contains(shown, "Esc to detach") || !strings.Contains(shown, "Codex review context") {
		t.Error("missing snapshot controls", shown)
	}
	if prompt := w.prompt("Next"); !strings.Contains(prompt, "missing()") || strings.Contains(prompt, "Unknown function") || strings.Contains(prompt, "Advice from Codex") {
		t.Fatal("lost source-only selection", prompt)
	}
	keyboard(w, tcell.KeyEscape)
	if strings.Contains(w.prompt("Next"), "missing()") {
		t.Error("Esc did not detach the source")
	}
	main := filepath.Join(w.dir, "main.ferro")
	if err := os.WriteFile(main, []byte(initialText), 0600); err != nil {
		t.Fatal(err)
	}
	scriptedChat(t, w, proposedText, false)
	typeText(w, "Propose that change.")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	checkFile(t, main, initialText)
	if w.edits.pending == nil {
		t.Fatal("detaching a handoff bypassed review")
	}
	typeText(w, "/new")
	keyboard(w, tcell.KeyEnter)
	if w.edits.pending != nil || w.proposal.kind != "" || strings.Contains(w.prompt("Next"), "Why?") {
		t.Fatal("/new retained a prior proposal or conversation")
	}
	typeText(w, "Change old to new.")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	checkFile(t, main, "// extra\n"+strings.ReplaceAll(initialText, "old", "new"))
	if w.runs.target != nil {
		t.Fatal("/new retained the old diagnostic")
	}
}

func TestSideSnapshotDetachAndNewArePerProvider(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	p.screen.SetSize(160, 30)
	p.paint(p.screen)
	keyboard(w, tcell.KeyTab)
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	p.paint(p.screen)
	if text := screenText(p.screen); strings.Count(text, "Esc to detach") != 2 || !strings.Contains(text, "main.ferro:3:4") {
		t.Error("missing side snapshot controls", text)
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlG)
	if w.menu != "Stage in Chat" {
		t.Fatal("detaching future context must not change the last reply's preview")
	}
	keyboard(w, tcell.KeyEscape)
	requests := make(chan string, 1)
	w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error {
		requests <- r.Prompt
		emit("Later")
		return nil
	}
	followUp := func() string {
		typeText(w, "Next")
		keyboard(w, tcell.KeyEnter)
		finishSideRequests(t, w)
		return <-requests
	}
	if prompt := followUp(); strings.Contains(prompt, "missing()") || !strings.Contains(prompt, "How do I fix it?") {
		t.Error("Esc should detach only the snapshot", prompt)
	}
	keyboard(w, tcell.KeyTab)
	if prompt := followUp(); !strings.Contains(prompt, "missing()") {
		t.Error("Esc detached another provider's snapshot", prompt)
	}
	typeText(w, "/new")
	keyboard(w, tcell.KeyEnter)
	if prompt := followUp(); strings.Contains(prompt, "How do I fix it?") || strings.Contains(prompt, "missing()") {
		t.Error("/new retained a previous comparison", prompt)
	}
}

func TestChatOrdinaryAttachmentIsAlwaysSingleUse(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, "Done.", false)
	w.attachText("Compiler answer", "private tool result")
	typeText(w, "Explain.")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	if strings.Contains(w.prompt("Next"), "private tool result") {
		t.Fatal("ordinary tool output was retained as a reviewer handoff")
	}
}
