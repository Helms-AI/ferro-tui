package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestBuilderRevisionReceipts(t *testing.T) {
	w, m := templatePreviewFixture(t)
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add the file count")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "unfinished instruction")
	b := &w.mods.builder
	s := composerScreen(t, 40, 14)
	for _, step := range []struct {
		key         tcell.Key
		name, delta string
	}{
		{tcell.KeyCtrlZ, "Undo", "Metrics 3 → 2"},
		{tcell.KeyCtrlY, "Redo", "Metrics 2 → 3"},
	} {
		keyboard(w, step.key)
		w.paint(s)
		text := screenText(s)
		_, receipt, found := strings.Cut(text, "You  "+step.name)
		if !found || !strings.Contains(receipt, step.delta) || b.instruction.text() != "unfinished instruction" || strings.Contains(text, "You  unfinished") {
			t.Fatal("history navigation needs a fresh receipt without consuming typed edits", text)
		}
	}
}

func TestLocalSectionEdits(t *testing.T) {
	w, m := templatePreviewFixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	submit := func(text string) {
		t.Helper()
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, text)
		keyboard(w, tcell.KeyEnter)
	}
	submit("Add Tool Readiness as a section")
	if b.stage != builderChat || b.request.Prompt != "" || b.replies != nil || b.history.Revision() != 2 || len(b.preview.entry.View) != 3 || b.preview.entry.View[2].Label != "Tool Readiness" || b.instruction.text() != "" {
		t.Fatal("missing local section", w.notice)
	}
	submit("Undo")
	if len(b.preview.entry.View) != 2 || len(b.turns) != 2 || !strings.Contains(b.turns[1].result, "Metrics 4 → 2") {
		t.Fatal("undo did not remove one section")
	}
	submit("Redo")
	if len(b.preview.entry.View) != 3 || len(b.turns) != 3 || !strings.Contains(b.turns[2].result, "Metrics 2 → 4") {
		t.Fatal("redo did not restore section")
	}
	for _, text := range []string{"Add tool readiness as a section.", "Add Unknown as a section"} {
		submit(text)
		if w.notice == "" || b.instruction.text() != text || b.history.Revision() != 4 || b.stage != builderChat || b.request.Prompt != "" || b.replies != nil {
			t.Fatal("invalid section left local review or lost input", text, w.notice)
		}
	}
	submit("Add Tool Readiness as a section and run tests")
	if b.stage != builderReview || b.replies != nil || b.history.Revision() != 4 {
		t.Fatal("compound request hijacked")
	}
}

func TestLocalSectionSaveAndActionReview(t *testing.T) {
	w, e := offlineRevisionFixture(t, "mod")
	w.bin = t.TempDir()
	if err := os.WriteFile(filepath.Join(w.bin, "ferro"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	w.ready["test"] = true
	s := composerScreen(t, 96, 28)
	w.paint(s)
	typeText(w, "/Add Quality Checks as a section")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.history.Revision() != 2 || b.replies != nil || b.request.Prompt != "" {
		t.Fatal("offline section failed", w.notice)
	}
	keyboard(w, tcell.KeyTab)
	w.paint(s)
	if !strings.Contains(screenText(s), "Check project · Preview") {
		t.Fatal("missing action preview", screenText(s))
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 {
		t.Fatal("action dispatched in preview")
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "Check project") || !strings.Contains(w.question, "Run tests") || string(mustRead(t, e.Path)) != e.Source {
		t.Fatal("missing command review or premature write", w.notice)
	}
	typeText(w, "y")
	finishRevisionScan(t, w)
	next := w.modNamed(e.ID)
	if next == nil || next.ChatEnabled || len(next.Commands) != 3 || next.Commands[0].Action != "build" || next.Commands[1].Action != "check" || next.Commands[2].Action != "test" || w.busy != "" || len(w.runs.latest) != 0 {
		t.Fatal("reviewed command set not preserved", w.notice)
	}
	// The host classifies check as inspection and test as execution.
	// A save approval must never authorize execution.
	w.dashboardAction(next, "test")
	if w.confirm == nil || !strings.Contains(w.question, "test") || w.busy != "" || len(w.runs.latest) != 0 {
		t.Fatal("saved action skipped run approval", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
}
