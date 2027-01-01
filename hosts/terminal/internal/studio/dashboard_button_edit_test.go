package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestLocalButtonSaveAndActionReview(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.bin = t.TempDir()
	if err := os.WriteFile(filepath.Join(w.bin, "ferro"), []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	w.ready["test"] = true
	typeText(w, "Edit dashboard Quality: Add a Run tests button")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.history.Revision() != 2 || len(b.preview.entry.Commands) != 2 || !strings.Contains(b.turns[0].result, "Run tests button 0 → 1") {
		t.Fatal("missing reviewed action", b.turns, w.notice)
	}
	typeText(w, "Remove the Build button")
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 3 || len(b.preview.entry.Commands) != 1 || b.preview.entry.Commands[0].Action != "test" || !strings.Contains(b.turns[1].result, "Build project button 1 → 0") {
		t.Fatal("wrong button removed", b.turns)
	}
	keyboard(w, tcell.KeyCtrlZ)
	keyboard(w, tcell.KeyCtrlY)
	keyboard(w, tcell.KeyTab)
	screen := composerScreen(t, 108, 28)
	w.paint(screen)
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(screenText(screen), "Run tests · Preview") || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 {
		t.Fatal("unsafe preview", screenText(screen))
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil || !strings.Contains(w.question, "Run tests") || !strings.Contains(w.question, "Build project") {
		t.Fatal("changes missing from review")
	}
	typeText(w, "n")
	if !e.Current() {
		t.Fatal("cancel changed manifest")
	}
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "y")
	finishRevisionScan(t, w)
	next := w.modNamed(e.ID)
	if next == nil || len(next.Commands) != 1 || next.Commands[0].Action != "test" || next.ChatEnabled || w.busy != "" || len(w.runs.latest) != 0 {
		t.Fatal("unexpected saved actions", w.notice)
	}
	w.dashboardAction(next, "test")
	if w.confirm == nil || !strings.Contains(w.question, "test") || w.busy != "" || len(w.runs.latest) != 0 {
		t.Fatal("save authorized a run", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
}

func TestButtonNamedSection(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	typeText(w, "Edit dashboard Quality: Add saved dashboard Buttons as a section")
	keyboard(w, tcell.KeyEnter)
	if strings.Contains(w.notice, "Choose one button") {
		t.Fatal("intercepted saved dashboard title")
	}
}
