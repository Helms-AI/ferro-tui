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

func checkedSource(t *testing.T) (*workspace, string) {
	t.Helper()
	w, path := hunkFixture(t, "Review")
	scriptedChat(t, w, "unexpected", false)
	w.refresh()
	action, _ := w.lookup("check")
	w.show("output")
	w.finishTool(action, runner.Result{Text: "compiler output", Failed: true, Diagnostics: []runner.Diagnostic{
		{File: "main.ferro", Line: 3, Column: 1, Message: "Unknown identifier old"},
	}}, time.Now())
	return w, path
}

func editExternally(t *testing.T, path string) {
	t.Helper()
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(initialText, "old", "new", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	// Replacement has exactly the same size and modification time.
	if err := os.Chtimes(path, before.ModTime(), before.ModTime()); err != nil {
		t.Fatal(err)
	}
}

func TestSourceRevisionRefreshAndReturn(t *testing.T) {
	for _, route := range []string{"refresh", "return", "share", "approved edit", "new file", "removed file"} {
		t.Run(route, func(t *testing.T) {
			w, path := checkedSource(t)
			keyboard(w, tcell.KeyCtrlL)
			if strings.Contains(w.resultName, "Stale") {
				t.Fatal("unchanged source invalidated report")
			}
			if route == "return" {
				w.compareAgents()
			}
			switch route {
			case "approved edit":
				keyboard(w, tcell.KeyF6)
				typeText(w, " ")
				keyboard(w, tcell.KeyEnter)
				typeText(w, "y")
			case "new file":
				if err := os.WriteFile(filepath.Join(w.dir, "added.ferro"), []byte("added"), 0600); err != nil {
					t.Fatal(err)
				}
			case "removed file":
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			default:
				editExternally(t, path)
			}
			switch route {
			case "return":
				keyboard(w, tcell.KeyCtrlX)
			case "share":
				keyboard(w, tcell.KeyCtrlK)
				if w.menu == "Ask agents" {
					t.Fatal("offered old diagnostic with current excerpt")
				}
			default:
				keyboard(w, tcell.KeyCtrlL)
			}
			if !strings.Contains(w.resultName, "Stale") {
				t.Error("old report still current", w.resultName)
			}
			keyboard(w, tcell.KeyF7)
			if !strings.Contains(w.options()[0].detail, "Stale") {
				t.Error("F7 has no stale warning")
			}
			keyboard(w, tcell.KeyEnter)
			if w.output != "compiler output" || !w.hasDiagnostics() {
				t.Fatal("old report disappeared")
			}
			keyboard(w, tcell.KeyCtrlK)
			if w.menu == "Ask agents" || !strings.Contains(w.notice, "Ctrl+T") {
				t.Fatal("comparison should offer a fresh check", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyCtrlG)
			if w.attachment != "" || !strings.Contains(w.notice, "Ctrl+T") {
				t.Fatal("attached stale diagnostic", w.attachment, w.notice)
			}
			typeText(w, "r")
			keyboard(w, tcell.KeyCtrlG)
			if w.attachment != "" || w.busy != "" {
				t.Fatal("attached stale raw log or reran a command")
			}
		})
	}
}

func TestSourceRevisionDuringRun(t *testing.T) {
	w, path := checkedSource(t)
	beginRun(t, w)
	editExternally(t, path)
	finishRun(t, w)
	if !strings.Contains(w.resultName, "Stale") || w.output != "completed output" {
		t.Fatal("late result claimed current revision", w.resultName, w.output)
	}
}

func TestLocalContextRecheckedOnSend(t *testing.T) {
	for _, route := range []string{"chat", "comparison", "retry"} {
		t.Run(route, func(t *testing.T) {
			w, path := checkedSource(t)
			if route == "comparison" {
				keyboard(w, tcell.KeyCtrlK)
				typeText(w, "Explain this error")
				keyboard(w, tcell.KeyEnter)
				if w.confirm == nil {
					t.Fatal("missing send approval")
				}
			} else {
				keyboard(w, tcell.KeyCtrlG)
				typeText(w, "Explain this error")
				if route == "retry" {
					keyboard(w, tcell.KeyEnter)
					finishChat(t, w, true)
					keyboard(w, tcell.KeyCtrlY)
				}
			}
			editExternally(t, path)
			if route == "comparison" {
				typeText(w, "y")
			} else {
				keyboard(w, tcell.KeyEnter)
			}
			if w.busy != "" || w.active().Pane == "agent" || !strings.Contains(w.notice, "Ctrl+T") {
				if w.cancel != nil {
					w.cancel()
				}
				w.parallel.stop()
				t.Fatal("obsolete context sent", w.active().Pane, w.busy, w.notice)
			}
			if route != "comparison" && w.draft.text() != "Explain this error" {
				t.Fatal("draft lost")
			}
		})
	}
}

func TestSourceRefreshPreservesSelectionAndHonorsDeletion(t *testing.T) {
	w, path := checkedSource(t)
	w.show("source")
	if err := os.WriteFile(filepath.Join(w.dir, "aaa.ferro"), []byte("other source"), 0600); err != nil {
		t.Fatal(err)
	}
	editExternally(t, path)
	keyboard(w, tcell.KeyCtrlG)
	if w.attachmentName != "main.ferro" || !strings.Contains(w.attachment, "new") {
		t.Fatal("wrong source revision", w.attachmentName, w.attachment)
	}
	keyboard(w, tcell.KeyEscape)
	w.show("source")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyCtrlG)
	if w.attachment != "" {
		t.Fatal("attached a different file or deleted source", w.attachmentName)
	}
}

func TestOpeningRunsRechecksSourceRevision(t *testing.T) {
	w, path := checkedSource(t)
	editExternally(t, path)
	keyboard(w, tcell.KeyF7)
	if !strings.Contains(w.options()[0].detail, "Stale") {
		t.Fatal("old report offered as current")
	}
}
