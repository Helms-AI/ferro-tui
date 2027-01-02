package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestTemplateFileFollowupPrivacy(t *testing.T) {
	for _, request := range []string{
		"Open dashboard templates from team views.json",
		"Export dashboard Pulse to team.json",
		"Export dashboard Pulse to team.json then run tests",
		"Export a dashboard pack",
		"Export a dashboard pack for Pulse to team.json",
		"Export a dashboard pack to team.json",
		"Export a dashboard pack for Pulse to team.json then run tests",
	} {
		for _, phase := range []string{"active", "finished"} {
			t.Run(phase+"/"+request, func(t *testing.T) {
				w := queueTwo(t)
				original := slices.Clone(w.chat.queue)
				w.draft.set("unsent note")
				keyboard(w, tcell.KeyLeft)
				keyboard(w, tcell.KeyCtrlY)
				typeText(w, "y")
				edit := w.chat.editing
				if edit == nil {
					t.Fatal("missing follow-up editor")
				}
				w.draft.set(request)
				if phase == "finished" {
					finishChat(t, w, false)
				}
				turns := len(w.history)
				keyboard(w, tcell.KeyEnter)
				if w.chat.editing != edit || w.draft.text() != request || !slices.Equal(original[1:], w.chat.queue) ||
					len(w.history) != turns || w.menu != "" || w.confirm != nil ||
					!strings.Contains(w.notice, "Esc") || strings.Contains(w.notice, "team") {
					t.Fatalf("%s reply: path-bearing request escaped the editor or lost its correction hint", phase)
				}
				keyboard(w, tcell.KeyEscape)
				if phase == "active" {
					finishChat(t, w, false)
				}
				if w.draft.text() != "unsent note" || w.draft.pos != len("unsent note")-1 ||
					!slices.Equal(w.chat.queue, original) || len(w.history) != 2 || w.busy != "" {
					t.Fatal("Esc failed to restore the original draft and queue")
				}
			})
		}
	}
}

func TestTemplateFileFollowupProse(t *testing.T) {
	w := queueTwo(t)
	keyboard(w, tcell.KeyCtrlY)
	const question = "How do I open dashboard templates from JSON?"
	w.draft.set(question)
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	if len(w.history) != 6 || w.history[2].body != question || w.history[4].body != "Second" {
		t.Fatal("unexpected routing of a general question")
	}
}
