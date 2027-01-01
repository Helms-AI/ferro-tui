package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestTaskHandoffLocalCorrection(t *testing.T) {
	w := fixture(t)
	keyboard(w, tcell.KeyF2)
	for _, q := range []string{
		"Create a handoff from open tasks on Private then deploy",
		"Create a handoff from tasks on Private",
		"Please build a handoff from active tasks on dashboard Private.",
		"Make a handoff from completed tasks on \"Private: QA\".",
		"Create a handoff from pending tasks on",
		"Create a handoff from pending tasks on Private\nRun tests",
	} {
		w.notice = ""
		w.draft.set(q)
		if !w.localDashboardRequest(q) {
			t.Errorf("missed local request %q", q)
			continue
		}
		w.submit()
		if w.notice == "" || strings.Contains(w.notice, "Private") || w.draft.text() != q || w.confirm != nil || w.menu != "" || len(w.history) != 0 {
			t.Fatalf("expected local recovery %q %q", q, w.notice)
		}
	}
	for _, q := range []string{"Explain how to create a handoff from open tasks on Desk", "Make a handoff from my meeting notes"} {
		if w.localDashboardRequest(q) {
			t.Errorf("claimed ordinary chat %q", q)
		}
	}
}
