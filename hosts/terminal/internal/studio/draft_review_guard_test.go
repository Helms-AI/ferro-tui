package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDraftReviewGuards(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.TextWorkflow("Checklist", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	m.ReviewQuestion = "What should we verify?"
	if !w.previewFormTemplate(m) {
		t.Fatal("draft")
	}
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	typeText(w, "Pat")
	w.busy = "Running"
	keyboard(w, tcell.KeyCtrlK)
	if w.menu != builderMenu || w.notice == "" {
		t.Fatal("missing busy feedback", w.menu, w.notice)
	}
	w.busy = ""
	for _, cols := range []int{40, 80, 110} {
		s := composerScreen(t, cols, 22)
		w.paint(s)
		if !strings.Contains(screenText(s), "^K Review") {
			t.Fatal("missing draft shortcut", cols)
		}
	}
	keyboard(w, tcell.KeyCtrlK)
	if w.menu != "Ask agents" {
		t.Fatal(w.menu, w.notice)
	}
	keyboard(w, tcell.KeyF9)
	if w.menu != "Ask agents" {
		t.Fatal("lost draft to global shortcut")
	}
	keyboard(w, tcell.KeyBacktab)
	typeText(w, " ")
	if w.parallel.form.include {
		t.Fatal("unexpected attachment")
	}
	if err := w.mods.builder.history.Push(m); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || !strings.Contains(w.notice, "changed") {
		t.Fatal("stale review", w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != builderMenu {
		t.Fatal("lost builder")
	}
}
