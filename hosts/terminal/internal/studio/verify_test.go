package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

func recordChecks(t *testing.T, w *workspace) {
	t.Helper()
	for _, id := range []string{"test", "build", "check"} {
		action, ok := w.lookup(id)
		if !ok {
			t.Fatal("missing action", id)
		}
		w.finishTool(action, runner.Result{Text: id + " output"}, time.Now())
	}
}

func TestChangeInvalidatesResultsAndRecheck(t *testing.T) {
	w, _ := hunkFixture(t, "Review")
	w.bin = t.TempDir()
	if err := os.WriteFile(filepath.Join(w.bin, "ferro"), []byte("#!/bin/sh\necho '{\"ok\":true,\"diagnostics\":[]}'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	recordChecks(t, w)
	original := w.runs.latest[0]
	n, err := decodeLayout(`{"pane":"panel","title":"Results","items":[{"label":"Check","binding":"run.check"},{"label":"Test","binding":"run.test"},{"label":"Build","binding":"run.build"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	w.layout = n
	w.focus = 0
	s := composerScreen(t, 80, 22)
	assertStale := func(count int) {
		t.Helper()
		w.paint(s)
		if got := screenText(s); strings.Count(got, "Stale ·") != count || strings.Count(got, "Live ·") != 3-count {
			t.Errorf("expected %d stale results\n%s", count, got)
		}
	}
	assertStale(0)
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "n")
	keyboard(w, tcell.KeyEscape)
	assertStale(0)
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	if !strings.Contains(w.notice, "Ctrl+T") || !strings.Contains(w.resultName, "Stale") {
		t.Errorf("missing edit status %q / %q", w.notice, w.resultName)
	}
	assertStale(3)
	if _, at, _ := w.lastRun("check"); at != original.at {
		t.Error("edit changed the report time")
	}
	keyboard(w, tcell.KeyF7)
	for _, row := range w.options() {
		if !strings.Contains(row.detail, "Stale") {
			t.Error("no warning on historical report", row.detail)
		}
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlT)
	finishChat(t, w, false)
	if !strings.Contains(w.output, "Checks passed") || strings.Contains(w.resultName, "Stale") {
		t.Error(w.output, w.resultName)
	}
	w.layout = n
	w.focus = 0
	assertStale(2)
	w.undoSource()
	typeText(w, "y")
	if !strings.Contains(w.notice, "Ctrl+T") {
		t.Error("missing undo verification", w.notice)
	}
	assertStale(3)
	keyboard(w, tcell.KeyF7)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if w.output != "check output" || !strings.Contains(w.resultName, "Stale") {
		t.Error("lost historical report", w.output, w.resultName)
	}
}

func TestRecheckTracksSelectedError(t *testing.T) {
	const unchanged = "Unknown name"
	for _, tc := range []struct {
		label  string
		result runner.Result
		want   string
	}{
		{"same", runner.Result{Failed: true, Diagnostics: []runner.Diagnostic{{File: "main.ferro", Line: 3, Column: 1, Message: unchanged}}}, "remains"},
		{"moved", runner.Result{Failed: true, Diagnostics: []runner.Diagnostic{{File: "./main.ferro", Line: 4, Column: 3, Message: unchanged}}}, "moved to main.ferro:4:3"},
		{"ambiguous", runner.Result{Failed: true, Diagnostics: []runner.Diagnostic{{File: "main.ferro", Line: 4, Column: 3, Message: unchanged}, {File: "main.ferro", Line: 5, Column: 3, Message: unchanged}}}, "could not match"},
		{"other file", runner.Result{Failed: true, Diagnostics: []runner.Diagnostic{{File: "other.ferro", Line: 3, Column: 1, Message: unchanged}}}, "could not match"},
		{"other message", runner.Result{Failed: true, Diagnostics: []runner.Diagnostic{{File: "main.ferro", Line: 3, Column: 1, Message: "Other"}}}, "could not match"},
		{"tool failure", runner.Result{Failed: true, Text: "failed"}, "could not match"},
		{"untrusted stdout", runner.Result{Text: "Checks passed."}, "could not match"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			w := fixture(t)
			path := filepath.Join(w.dir, "main.ferro")
			if err := os.WriteFile(path, []byte(initialText), 0600); err != nil {
				t.Fatal(err)
			}
			action, _ := w.lookup("check")
			w.finishTool(action, runner.Result{Failed: true, Diagnostics: []runner.Diagnostic{
				{File: path, Line: 1, Column: 1, Message: "Not selected"},
				{File: path, Line: 3, Column: 1, Message: unchanged},
			}}, time.Now())
			w.show("output")
			keyboard(w, tcell.KeyDown)
			keyboard(w, tcell.KeyCtrlG)
			w.prefs.Mode = "Review"
			w.answer(proposedText)
			w.accept()
			w.finishTool(action, tc.result, time.Now())
			if !strings.Contains(strings.ToLower(w.notice), tc.want) {
				t.Errorf("wanted %q after edit, got %q", tc.want, w.notice)
			}
			w.undoSource()
			typeText(w, "y")
			w.finishTool(action, runner.Result{Failed: true, Diagnostics: []runner.Diagnostic{{File: path, Line: 3, Column: 1, Message: unchanged}}}, time.Now())
			if !strings.Contains(w.notice, "remains") {
				t.Errorf("lost target after undo %q", w.notice)
			}
		})
	}
}

func TestVerifyRespectsPolicy(t *testing.T) {
	w := fixture(t)
	cmd, _ := w.lookup("check")
	cmd.Program = "/bin/echo"
	for _, risk := range []string{"execute", "write", "private"} {
		cmd.Risk = risk
		w.commands = []runner.Command{cmd}
		keyboard(w, tcell.KeyCtrlT)
		if w.busy != "" || (w.confirm != nil) != (risk != "private") || w.notice == "" && w.confirm == nil {
			t.Fatalf("wrong handling of %s %q", risk, w.notice)
		}
		keyboard(w, tcell.KeyEscape)
	}
}
