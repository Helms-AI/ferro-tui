package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestDiscoverDashboardMods(t *testing.T) {
	for _, question := range []string{"/mod capabilities", "What can dashboard Mods do?"} {
		p := newPointerTest(t, "Chat")
		w := p.workspace
		w.agents = nil
		w.attachment = "private"
		w.draft.set(question)
		w.submit()
		if w.menu != "Dashboard Mods" || w.busy != "" || len(w.history) != 0 {
			t.Fatalf("expected local guide for %q, got %s %s", question, w.menu, w.notice)
		}
		p.screen.SetSize(40, 14)
		typeText(w, "run.test")
		p.paint(p.screen)
		if rows := w.options(); len(rows) != 1 || !strings.Contains(screenText(p.screen), "run.test") {
			t.Fatalf("search did not isolate test metric: %s", screenText(p.screen))
		}
		keyboard(w, tcell.KeyEnter)
		if w.menu != "" || !strings.HasPrefix(w.draft.text(), "Build a dashboard") || !strings.Contains(w.draft.text(), "run.test") || w.attachment != "private" || w.busy != "" {
			t.Fatal("expected editable draft without sending", w.draft.text())
		}
		w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
		w.prefs.Agent = "codex"
		w.submit()
		if w.mods.builder.stage != builderReview || strings.Contains(w.mods.builder.request.Prompt, "private") || w.mods.builder.cancel != nil {
			t.Fatal("expected separate review without private data")
		}
	}
}

func TestModCapabilityCompletion(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	typeText(w, "/mod cap")
	keyboard(w, tcell.KeyTab)
	if strings.TrimSpace(w.draft.text()) != "/mod capabilities" {
		t.Fatal(w.draft.text())
	}
}

func TestDashboardGuideKeyboard(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	if opts := w.commandChoices("/"); len(opts) == 0 || opts[0].label != "/help" {
		t.Error("slash no longer starts with help")
	}
	w.draft.set("/mod capabilities")
	w.submit()
	p.screen.SetSize(40, 14)
	typeText(w, "last test")
	p.paint(p.screen)
	for _, word := range []string{"Last test", "Enter Draft", "Esc Back"} {
		if !strings.Contains(screenText(p.screen), word) {
			t.Errorf("missing %s", word)
		}
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.draft.text() != "" || w.busy != "" {
		t.Fatal("guide initiated work on dismiss")
	}
}
