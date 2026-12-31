package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestChatExpandsLongPrompts(t *testing.T) {
	w := fixture(t)
	screen := composerScreen(t, 106, 34)
	w.draft.set("first line\nsecond line\nthird line\nfourth line\nfifth line\nsixth line\nseventh line")
	w.history = []turn{{who: "You", body: "earlier message"}}
	w.paint(screen)
	for _, want := range []string{"earlier message", "Message first line", "seventh line"} {
		if !strings.Contains(screenText(screen), want) {
			t.Fatal("missing", want)
		}
	}
}
func TestChatPromptRecallAndSearch(t *testing.T) {
	w := fixture(t)
	w.history = []turn{{who: "You", body: "fix shipping\nwith standard delivery"}, {who: "Codex", body: "private reply"}, {who: "You", body: "another question"}, {who: "Codex", body: "ok"}}
	typeText(w, "unsent")
	keyboard(w, tcell.KeyUp)
	if w.draft.text() != "another question" {
		t.Fatal("no recall", w.draft.text())
	}
	keyboard(w, tcell.KeyUp)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyDown)
	if w.draft.text() != "unsent" {
		t.Fatal("lost unsent text", w.draft.text())
	}
	keyboard(w, tcell.KeyCtrlR)
	typeText(w, "shipping")
	if w.menu != "Prompt history" || len(w.options()) != 1 {
		t.Fatal(w.menu, len(w.options()))
	}
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != w.history[0].body || w.menu != "" || w.busy != "" {
		t.Fatal("did not restore", w.draft.text(), w.notice)
	}
	keyboard(w, tcell.KeyUp)
	if w.draft.text() != w.history[0].body || w.draft.pos > len("fix shipping") {
		t.Fatal("broke multiline navigation")
	}
	keyboard(w, tcell.KeyCtrlR)
	typeText(w, "private reply")
	if len(w.options()) != 0 {
		t.Fatal("recalled assistant response")
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != w.history[0].body {
		t.Fatal("search changed draft")
	}
}
func TestChatBusyFollowup(t *testing.T) {
	for _, mode := range []string{"send", "cancel", "review", "edit", "later"} {
		t.Run(mode, func(t *testing.T) {
			w := fixture(t)
			answer := "first"
			if mode == "review" {
				answer = publicAction
			}
			scriptedChat(t, w, answer, false)
			typeText(w, "hello")
			keyboard(w, tcell.KeyEnter)
			typeText(w, "next question")
			keyboard(w, tcell.KeyEnter)
			if w.draft.text() != "" || !strings.Contains(w.notice, "Queued") {
				t.Errorf("missing queue %q %q", w.notice, w.draft.text())
			}
			if mode == "edit" {
				keyboard(w, tcell.KeyCtrlY)
				if w.draft.text() != "next question" {
					t.Fatal("could not edit")
				}
			}
			if mode == "later" {
				typeText(w, "different draft")
			}
			finishChat(t, w, mode == "cancel")
			if mode == "send" {
				if len(w.history) != 4 || w.history[2].body != "next question" {
					t.Fatal("no single followup", w.history)
				}
			} else if len(w.history) != 2 {
				t.Fatal("follow-up should wait", mode)
			}
			if mode == "review" || mode == "cancel" {
				typeText(w, "/queue")
				keyboard(w, tcell.KeyEnter)
				if w.draft.text() != "next question" || w.busy != "" {
					t.Fatal("did not hold", w.notice, w.draft.text())
				}
			}
			if mode == "later" && w.draft.text() != "different draft" {
				t.Fatal("lost later draft")
			}
		})
	}
}
func TestChatGuardsDraftAndApproval(t *testing.T) {
	for _, key := range []tcell.Key{tcell.KeyCtrlQ, tcell.KeyCtrlC, tcell.KeyF5} {
		w := fixture(t)
		scriptedChat(t, w, publicAction, false)
		w.answer(publicAction)
		w.draft.set("unfinished")
		change := func() {
			if key == tcell.KeyF5 {
				w.pick("offline")
			} else {
				keyboard(w, key)
			}
		}
		change()
		if w.confirm == nil || w.quit {
			t.Fatalf("no guard %v", key)
		}
		typeText(w, "n")
		if w.draft.text() != "unfinished" || w.proposal.kind == "" || w.quit || w.prefs.Agent != "codex" {
			t.Fatal("discarded despite cancel")
		}
		change()
		typeText(w, "y")
		if key == tcell.KeyF5 {
			if w.prefs.Agent != "offline" || w.draft.text() != "" || w.proposal.kind != "" {
				t.Fatal("draft crossed provider")
			}
		} else if !w.quit {
			t.Fatal("did not quit")
		}
	}
}

func TestPromptPickerCanRecoverExistingDraft(t *testing.T) {
	w := fixture(t)
	w.history = []turn{{who: "You", body: "previous prompt"}}
	w.draft.set("unfinished")
	keyboard(w, tcell.KeyCtrlR)
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "previous prompt" {
		t.Fatal(w.draft.text())
	}
	keyboard(w, tcell.KeyDown)
	if w.draft.text() != "unfinished" {
		t.Fatal("selection overwrote existing draft")
	}
}

func TestGuardInterruptedQuit(t *testing.T) {
	w := fixture(t)
	w.chat.failed = &chatAttempt{draft: "interrupted"}
	keyboard(w, tcell.KeyCtrlQ)
	if w.quit || w.confirm == nil {
		t.Fatal("lost interrupted prompt")
	}
	typeText(w, "n")
	if w.quit || w.chat.failed == nil {
		t.Fatal("cancel lost recovery")
	}
}
