package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func queueTwo(t *testing.T) *workspace {
	t.Helper()
	w := fixture(t)
	scriptedChat(t, w, "OK", false)
	for _, text := range []string{"Start", "First", "Second"} {
		typeText(w, text)
		keyboard(w, tcell.KeyEnter)
	}
	if len(w.chat.queue) != 2 {
		t.Fatalf("expected two follow-ups, got %d", len(w.chat.queue))
	}
	return w
}

func TestChatQueueEditKeepsPosition(t *testing.T) {
	w := queueTwo(t)
	keyboard(w, tcell.KeyCtrlY)
	typeText(w, " edited")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	if len(w.history) != 6 || w.history[2].body != "First edited" || w.history[4].body != "Second" {
		t.Fatal("queued turns changed order", w.history)
	}
}

func TestChatQueueRestoreDoesNotResumeOthers(t *testing.T) {
	for _, when := range []string{"paused", "streaming"} {
		t.Run(when, func(t *testing.T) {
			w := queueTwo(t)
			if when == "paused" {
				finishChat(t, w, true)
				typeText(w, "/queue")
				keyboard(w, tcell.KeyEnter)
				keyboard(w, tcell.KeyEnter)
			} else {
				keyboard(w, tcell.KeyCtrlY)
			}
			if w.draft.text() != "First" {
				t.Fatal("missing restored draft", w.draft.text())
			}
			keyboard(w, tcell.KeyCtrlU)
			if when == "streaming" {
				finishChat(t, w, false)
			}
			typeText(w, "Unrelated")
			keyboard(w, tcell.KeyEnter)
			finishChat(t, w, false)
			if len(w.history) != 4 || w.history[2].body != "Unrelated" || !strings.Contains(w.queuedHint(), "Paused") {
				t.Fatal("restoring one follow-up restarted others", w.history, w.queuedHint())
			}
			typeText(w, "/queue")
			keyboard(w, tcell.KeyEnter)
			if w.draft.text() != "Second" || w.busy != "" || w.queuedHint() != "" {
				t.Fatal("could not manually recover remaining follow-up")
			}
		})
	}
}

func TestChatNewProtectsWork(t *testing.T) {
	for _, work := range []string{"queue", "Mod", "attachment", "hunks"} {
		t.Run(work, func(t *testing.T) {
			var w *workspace
			switch work {
			case "queue":
				w = queueTwo(t)
				finishChat(t, w, true)
			case "Mod":
				w = proposeGreeting(t, modWizard{name: "Greeting", menu: "Tools"}.manifest())
				typeText(w, " Lovelace")
				keyboard(w, tcell.KeyEscape)
			case "attachment":
				w = fixture(t)
				w.attachText("main.ferro", "private attachment")
			case "hunks":
				w, _ = hunkFixture(t, "Review")
				keyboard(w, tcell.KeyF6)
				typeText(w, " ")
				keyboard(w, tcell.KeyEscape)
			}
			startOver := func() {
				t.Helper()
				typeText(w, "/new")
				keyboard(w, tcell.KeyEnter)
				if w.confirm == nil {
					t.Fatal("no confirmation before discarding", work)
				}
			}
			startOver()
			typeText(w, "n")
			switch work {
			case "queue":
				if len(w.chat.queue) != 2 {
					t.Fatal("lost paused follow-ups")
				}
			case "Mod":
				if w.chat.action == nil || w.chat.action.textField().text() != "Ada Lovelace" {
					t.Fatal("lost Mod field edits")
				}
			case "attachment":
				if w.attachment != "private attachment" {
					t.Fatal("lost staged attachment")
				}
			case "hunks":
				if w.edits.pending == nil || w.edits.pending.review.Count() != 1 {
					t.Fatal("lost hunk selection")
				}
			}
			startOver()
			typeText(w, "y")
			if w.proposal.kind != "" || w.attachment != "" || len(w.chat.queue) > 0 || w.busy != "" || len(w.history) > 0 {
				t.Fatal("reset left prior state")
			}
		})
	}
}
