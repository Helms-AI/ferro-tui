package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDashboardFollowupEditStaysLocal(t *testing.T) {
	for _, phase := range []string{"streaming", "finished"} {
		t.Run(phase, func(t *testing.T) {
			w := queueTwo(t)
			original := slices.Clone(w.chat.queue)
			typeText(w, "unsent draft")
			keyboard(w, tcell.KeyLeft)
			keyboard(w, tcell.KeyCtrlY)
			typeText(w, "y")
			if w.chat.editing == nil || w.draft.text() != "First" {
				t.Fatal("expected first follow-up in editor")
			}
			if phase == "finished" {
				finishChat(t, w, false)
			}
			before, turns := w.chat.editing, len(w.history)
			for _, request := range []string{
				"Restore dashboard Private Pulse", "  Please inspect dashboard Secret.  ", "Preview previous dashboard Quality", "Copy dashboard Pulse as New",
				"Fix Mod Greeting", "Fix manifest for Mod Greeting", "Recover Mod Greeting", "Recover Mod Greeting then run tests",
				"Which Mods are paused?", "Show broken Mods", "Show paused Mods", "Which Mods need attention?",
				"Show Mod health", "Build a Mod health dashboard",
			} {
				w.draft.set(request)
				keyboard(w, tcell.KeyEnter)
				if w.chat.editing != before || w.draft.text() != request || !slices.Equal(w.chat.queue, original[1:]) || len(w.history) != turns || w.menu != "" || !strings.Contains(w.notice, "Esc") {
					t.Fatalf("local edit sent, queued, or discarded: %q, %q", request, w.notice)
				}
			}
			keyboard(w, tcell.KeyEscape)
			if w.chat.editing != nil || !slices.Equal(w.chat.queue, original) || w.draft.text() != "unsent draft" || w.draft.pos != len("unsent draft")-1 {
				t.Fatal("Esc lost the queue or previous draft")
			}
			if phase == "streaming" {
				finishChat(t, w, false)
			}
			if len(w.history) != 2 || !slices.Equal(w.chat.queue, original) {
				t.Fatal("unexpected provider dispatch")
			}
		})
	}
}

func TestDashboardFollowupNormalQuestion(t *testing.T) {
	w := queueTwo(t)
	keyboard(w, tcell.KeyCtrlY)
	const question = "How do I restore dashboard settings?"
	w.draft.set(question)
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	if len(w.history) != 6 || w.history[2].body != question || w.history[4].body != "Second" {
		t.Fatal("ordinary question did not keep queue order")
	}
}
