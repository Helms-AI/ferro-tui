package studio

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

func diagnosticComparison(t *testing.T) *pointerTest {
	t.Helper()
	p := errorsPane(t)
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.prefs.Agent = "codex"
	w.parallel.stream = func(_ context.Context, req agent.Request, emit func(string)) error {
		emit("Advice from " + req.Provider.Name)
		return nil
	}
	t.Cleanup(w.parallel.stop)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyCtrlK)
	typeText(w, "How do I fix it?")
	return p
}

func TestDiagnosticHandoffRetryReviewRecheck(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	keyboard(w, tcell.KeyEnter)
	if strings.Contains(w.question, "missing()") {
		t.Fatal("excerpt shared by default", w.question)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	keyboard(w, tcell.KeyTab)
	w.draft.set("Propose a fix")
	main := filepath.Join(w.dir, "main.ferro")
	if err := os.WriteFile(main, []byte(initialText), 0600); err != nil {
		t.Fatal(err)
	}
	w.setDiagnostics(nil)
	keyboard(w, tcell.KeyCtrlG)
	if w.menu != "Stage in Chat" || w.attachment != "" {
		t.Fatal("answer staged without preview", w.menu, w.attachment)
	}
	p.paint(p.screen)
	shown := screenText(p.screen)
	for _, part := range []string{"Claude Code", "Codex", "How do I fix it?", "main.ferro:3:4", "Unknown function", "Advice from Claude Code", "Source excerpt"} {
		if !strings.Contains(shown, part) {
			t.Errorf("missing %q in preview\n%s", part, shown)
		}
	}
	keyboard(w, tcell.KeyDown)
	typeText(w, " ") // remove original question
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyDown)
	typeText(w, " ") // include the original source snapshot
	p.paint(p.screen)
	shown = screenText(p.screen)
	if strings.Contains(shown, "How do I fix it?") || !strings.Contains(shown, "missing()") {
		t.Error("preview doesn't follow toggles", shown)
	}
	keyboard(w, tcell.KeyEnter)
	body := w.attachment
	if w.active().Pane != "chat" || w.draft.text() != "Propose a fix" || w.attachmentName != "Claude Code answer" || w.busy != "" || len(w.history) > 0 {
		t.Fatal("unexpected send or overwrite", w.notice)
	}
	for _, part := range []string{"Advice from Claude Code", "main.ferro:3:4", "Unknown function", "missing()"} {
		if !strings.Contains(body, part) {
			t.Error("missing", part, body)
		}
	}
	for _, part := range []string{"How do I fix it?", "Advice from Codex", w.dir, "Bad declaration", "untouched"} {
		if strings.Contains(body, part) {
			t.Error("leaked", part, body)
		}
	}
	scriptedChat(t, w, proposedText, false)
	w.prefs.Mode = "Auto edit"
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, true)
	keyboard(w, tcell.KeyCtrlY)
	if w.attachment != body || w.draft.text() != "Propose a fix" {
		t.Fatal("retry lost selection", w.attachment)
	}
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	checkFile(t, main, initialText)
	if w.proposal.kind != "diff" {
		t.Fatal("missing proposal", w.notice)
	}
	keyboard(w, tcell.KeyF6)
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("staged reply bypassed approval")
	}
	typeText(w, "y")
	checkFile(t, main, strings.Replace(initialText, "old", "new", 1))
	w.bin = t.TempDir()
	if err := os.WriteFile(filepath.Join(w.bin, "ferro"), []byte("#!/bin/sh\necho '{\"ok\":true,\"diagnostics\":[]}'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyCtrlT)
	finishChat(t, w, false)
	if !strings.Contains(w.notice, "cleared") {
		t.Error("no clean check verdict", w.notice)
	}
	w.undoSource()
	typeText(w, "y")
	checkFile(t, main, initialText)
	action, _ := w.lookup("check")
	w.finishTool(action, runner.Result{Failed: true, Diagnostics: []runner.Diagnostic{{File: main, Line: 3, Column: 4, Message: "Unknown function"}}}, time.Now())
	if !strings.Contains(w.notice, "remains") {
		t.Error("undo lost diagnostic", w.notice)
	}
}

func TestDiagnosticPreviewConsentAndNarrowViewport(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	p.screen.SetSize(40, 14)
	keyboard(w, tcell.KeyTab)
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.question, "missing()") || strings.Contains(w.question, w.dir) {
		t.Fatal("missing bounded excerpt", w.question)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	w.attachmentName = "Existing"
	w.attachment = "preserve"
	keyboard(w, tcell.KeyCtrlG)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Source excerpt") {
		t.Error("missing controls", screenText(p.screen))
	}
	for range 3 {
		typeText(w, " ")
		keyboard(w, tcell.KeyDown)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.attachment != "preserve" || w.notice == "" {
		t.Error("empty handoff accepted")
	}
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("missing replace confirmation")
	}
	typeText(w, "n")
	keyboard(w, tcell.KeyEscape)
	if w.attachment != "preserve" || w.active().Pane != "agent" {
		t.Fatal("cancel lost draft")
	}
}

func TestComparisonReturnsToWorkspace(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	w.name = ""
	w.layout.Ratio = 63
	w.zoom = true
	originalFocus := w.focus
	w.active().local().scroll = 7
	w.priorLayout = &layoutCheckpoint{root: node{Pane: "files"}}
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	w.parallel.session("claude").draft.set("draft")
	w.setDiagnostics(nil)
	w.output = "other output"
	w.compareAgents()
	keyboard(w, tcell.KeyCtrlX)
	if w.focus != originalFocus || w.name != "" || w.layout.Ratio != 63 || !w.zoom || w.active().Pane != "output" || w.active().local().scroll != 7 || w.diagnostics.selected != 1 || !w.hasDiagnostics() || w.output != "Complete report" {
		t.Fatal("lost workspace", w.layout, w.focus, w.diagnostics, w.notice)
	}
	if w.parallel.session("claude").draft.text() != "draft" || len(w.parallel.session("codex").history) != 2 {
		t.Fatal("lost threads")
	}
	w.undoDashboard()
	if w.active().Pane != "files" {
		t.Fatal("comparison clobbered generated layout undo")
	}
}

func TestPreviewSourceIsBoundedAndRooted(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	path := filepath.Join(w.dir, "main.ferro")
	keyboard(w, tcell.KeyEscape)
	if err := os.WriteFile(path, []byte("1\n2\n3\n4\n5\nsecret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyCtrlK)
	typeText(w, "Check")
	keyboard(w, tcell.KeyTab)
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.question, "1\n2\n3\n4\n5") || strings.Contains(w.question, "\nsecret\n") {
		t.Error("wrong source range", w.question)
	}
	typeText(w, "n")
	keyboard(w, tcell.KeyEscape)
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path+".old", path); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyCtrlK)
	p.paint(p.screen)
	if strings.Contains(screenText(p.screen), "Source excerpt") {
		t.Error("offered an excerpt for a replaced symlink")
	}
}

func TestComparisonRestoreFromPaletteKeepsReportHonest(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	keyboard(w, tcell.KeyEscape)
	action, _ := w.lookup("check")
	w.finishTool(action, runner.Result{Failed: true, Text: "Prior report", Diagnostics: w.diagnostics.items}, time.Now())
	keyboard(w, tcell.KeyDown)
	typeText(w, "r")
	w.diagnostics.offset = 5
	w.compareAgents()
	keyboard(w, tcell.KeyF8)
	found := false
	for _, row := range w.options() {
		if row.label == "Back to workspace" {
			found = true
		}
	}
	if !found {
		t.Error("missing return from F8")
	}
	keyboard(w, tcell.KeyEscape)
	w.prefs.Layouts["Tools"] = node{Pane: "chat"}
	w.prefs.Mode = "Review"
	if err := os.WriteFile(filepath.Join(w.dir, "main.ferro"), []byte(initialText), 0600); err != nil {
		t.Fatal(err)
	}
	w.answer(proposedText)
	w.accept()
	w.finishTool(action, runner.Result{Text: "New report"}, time.Now())
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "back to workspace")
	keyboard(w, tcell.KeyEnter)
	if w.name != "" || w.active().Pane != "output" || w.output != "Prior report" || !strings.Contains(w.resultName, "Stale") || !w.diagnostics.raw || w.diagnostics.offset != 5 || w.diagnostics.selected != 1 {
		t.Error("report invalidated or preset overwritten", w.name, w.resultName, w.output, w.diagnostics)
	}
	if len(w.runs.latest) != 2 || w.runs.latest[0].result.Text != "New report" {
		t.Fatal("lost new run")
	}
}

func TestContextOnlyHandoffLabelsDestination(t *testing.T) {
	p := diagnosticComparison(t)
	w := p.workspace
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyCtrlG)
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	w.notice = ""
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Claude Code review context → Codex") || strings.Contains(w.attachment, "Advice from") || !strings.Contains(w.attachment, "Unknown function") {
		t.Error("lost context-only destination", w.attachmentName, w.attachment)
	}
}
