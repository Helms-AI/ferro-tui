package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestParseChatDock(t *testing.T) {
	for input, want := range map[string]string{
		"Move Chat to the right":                "right",
		"Move Chat to the left":                 "left",
		"Move Chat to the top":                  "above",
		"Move Chat to the bottom":               "below",
		" Please move Chat pane to the RIGHT. ": "right",
		"Move the Chat pane to the top.":        "above",
	} {
		if side, matched := parseChatDock(input); !matched || side != want {
			t.Errorf("%q got %q %t", input, side, matched)
		}
	}
	w := fixture(t)
	for _, input := range []string{
		"How can I move Chat to the right?", "Move Chat to the right in our app",
		"Move Chat to the right and save", "Move Chat to the left. Open a new pane",
		"Move Chat to the top\nRun tests", "Move Chat to the bottom of the page",
		"Move Chat to the right?", "Move Chat button to the right", "/layout Move Chat to the left",
	} {
		if side, matched := parseChatDock(input); matched || side != "" || w.localDashboardRequest(input) {
			t.Errorf("captured %q", input)
		}
	}
}

func TestChatDockIntentEditedFollowup(t *testing.T) {
	const input = "Please move Chat pane to the bottom."
	for _, finished := range []bool{false, true} {
		w := queueTwo(t)
		original := slices.Clone(w.chat.queue)
		w.draft.set("unsent")
		keyboard(w, tcell.KeyCtrlY)
		typeText(w, "y")
		edit := w.chat.editing
		if edit == nil {
			t.Fatal("missing follow-up editor")
		}
		w.draft.set(input)
		if finished {
			finishChat(t, w, false)
		}
		turns := len(w.history)
		keyboard(w, tcell.KeyEnter)
		if w.chat.editing != edit || w.draft.text() != input || !slices.Equal(w.chat.queue, original[1:]) || len(w.history) != turns || w.confirm != nil || w.menu != "" || !strings.Contains(w.notice, "Esc") {
			t.Fatalf("lost correction (finished %t)", finished)
		}
		keyboard(w, tcell.KeyEscape)
		if !slices.Equal(w.chat.queue, original) || w.draft.text() != "unsent" {
			t.Fatal("cancel lost original queue or draft")
		}
	}
}
