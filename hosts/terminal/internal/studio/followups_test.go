package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func sendFollowupText(w *workspace, text string) {
	typeText(w, text)
	keyboard(w, tcell.KeyEnter)
}

func TestFollowupManualPauseAndResume(t *testing.T) {
	w := queueTwo(t)
	sendFollowupText(w, "/queue pause")
	if !w.chat.held || !strings.Contains(w.queuedHint(), "Paused") || w.draft.text() != "" {
		t.Fatal("pause did not hold the queue", w.queuedHint(), w.notice)
	}
	sendFollowupText(w, "Third")
	if !strings.Contains(w.notice, "paused") || len(w.chat.queue) != 3 {
		t.Fatal("misleading enqueue", w.notice)
	}
	finishChat(t, w, false)
	if len(w.history) != 2 || !strings.Contains(w.queuedHint(), "/queue resume") {
		t.Fatal("manual pause lost", w.queuedHint())
	}
	sendFollowupText(w, "/queue resume")
	finishChat(t, w, false)
	if len(w.history) != 8 || w.history[2].body != "First" || w.history[4].body != "Second" || w.history[6].body != "Third" || w.queuedHint() != "" {
		t.Fatal("incorrect delivery order")
	}
}

func TestFollowupPauseCauseAndRevalidation(t *testing.T) {
	for _, kind := range []string{"model", "effort", "provider", "policy", "attachment", "draft", "review", "paste", "interrupted"} {
		t.Run(kind, func(t *testing.T) {
			w := queueTwo(t)
			switch kind {
			case "model":
				w.prefs.Models["codex"] = "other"
			case "effort":
				w.prefs.Efforts = map[string]string{"codex": "High"}
			case "provider":
				w.agents[0].Path += "-changed"
			case "policy":
				w.prefs.Mode = "Read only"
			case "attachment":
				w.attachText("private", "new")
			case "draft":
				w.draft.set("writing")
			case "review":
				w.proposal = proposal{kind: "ferro-action", body: "check"}
			case "paste":
				w.pasting = true
			}
			finishChat(t, w, kind == "interrupted")
			if len(w.history) != 2 || len(w.chat.queue) != 2 || !strings.Contains(strings.ToLower(w.queuedHint()), kind) {
				t.Fatal("missing pause cause", kind, w.queuedHint())
			}
			if kind == "interrupted" {
				sendFollowupText(w, "/queue resume")
				finishChat(t, w, false)
				if len(w.history) != 6 || !w.history[1].incomplete {
					t.Fatal("interrupted send was replayed")
				}
				return
			}
			if kind == "draft" || kind == "paste" {
				return
			}
			sendFollowupText(w, "/queue resume")
			if w.busy != "" || len(w.chat.queue) != 2 || !strings.Contains(strings.ToLower(w.notice), kind) {
				t.Fatal("unsafe resume", w.notice)
			}
		})
	}
}

func TestFollowupCancelEditRestoresDraftAndOrder(t *testing.T) {
	w := queueTwo(t)
	typeText(w, "my draft")
	keyboard(w, tcell.KeyLeft)
	w.menuAt(queueMenu)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("missing replace check")
	}
	typeText(w, "y")
	typeText(w, " modified")
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != "my draft" || w.draft.pos != 7 || w.chat.ctx.Err() != nil || len(w.chat.queue) != 2 || w.chat.queue[1].text != "Second" {
		t.Fatal("Esc interrupted request or dropped a draft", w.draft.text(), w.chat.ctx.Err())
	}
	keyboard(w, tcell.KeyEscape)
	if w.chat.ctx.Err() == nil {
		t.Fatal("second Esc did not stop")
	}
	finishChat(t, w, false)
}
func TestFollowupCancelAfterFinishAndUndo(t *testing.T) {
	w := queueTwo(t)
	typeText(w, "draft")
	keyboard(w, tcell.KeyCtrlY)
	typeText(w, "y")
	finishChat(t, w, false)
	keyboard(w, tcell.KeyEscape)
	if len(w.chat.queue) != 2 || w.chat.queue[0].text != "First" || !w.chat.held || w.draft.text() != "draft" {
		t.Fatal("edit did not survive completion", w.queuedHint())
	}
	keyboard(w, tcell.KeyCtrlZ)
	if w.draft.text() != "" {
		t.Fatal("undo history was lost")
	}
}

func TestFollowupWaitForBrowser(t *testing.T) {
	for _, view := range []string{"help", "details", "change", "other", "failure", "outline", "outline change", "outline cancel", "manage"} {
		t.Run(view, func(t *testing.T) {
			w := queueTwo(t)
			switch view {
			case "help":
				keyboard(w, tcell.KeyF1)
			case "outline", "outline change", "outline cancel", "manage":
				source, e := editDashboardFixture(t, "tools")
				w.mods.entries = source.mods.entries
				if view == "manage" {
					w.menuAt(modDetailMenu)
					w.inspectDashboard(e)
				} else {
					sendFollowupText(w, "Inspect dashboard pulse")
				}
				if w.menu != dashboardInspector {
					t.Fatal("outline did not open", w.notice)
				}
			default:
				sendFollowupText(w, "/details")
			}
			if view == "failure" {
				w.cancel()
			}
			finishChat(t, w, false)
			if len(w.history) != 2 {
				t.Fatal("sent while reading")
			}
			if view == "change" || view == "outline change" {
				w.prefs.Models["codex"] = "other"
			}
			if view == "other" {
				keyboard(w, tcell.KeyF5)
			}
			if view == "outline cancel" {
				keyboard(w, tcell.KeyCtrlC)
			} else {
				keyboard(w, tcell.KeyEscape)
			}
			if view == "outline change" && w.chat.cause != "model changed" {
				t.Fatal("expected model recheck", w.queuedHint())
			}
			if view == "help" || view == "details" || view == "outline" {
				if w.busy == "" {
					t.Fatal("queue stuck after closing", w.queuedHint())
				}
				finishChat(t, w, false)
				if len(w.history) != 6 {
					t.Fatal("failed to drain")
				}
			} else if w.busy != "" || !w.chat.held || len(w.chat.queue) != 2 {
				t.Fatal("unexpected automatic resume")
			}
		})
	}
}

func TestFollowupSendNow(t *testing.T) {
	for _, state := range []string{"send", "decline", "finished", "approval", "change", "draft", "cancel", "menu"} {
		t.Run(state, func(t *testing.T) {
			w := queueTwo(t)
			if state == "approval" {
				w.proposal = proposal{kind: "ferro-action", body: "check"}
			}
			if state == "menu" {
				sendFollowupText(w, "/queue")
				keyboard(w, tcell.KeyDown)
				typeText(w, "s")
			} else {
				sendFollowupText(w, "/queue now 2")
			}
			if state == "approval" {
				if w.confirm != nil || w.chat.ctx.Err() != nil || !strings.Contains(strings.ToLower(w.notice), "review") {
					t.Fatal("skipped pending review", w.notice)
				}
				finishChat(t, w, false)
				return
			}
			if w.confirm == nil || !strings.Contains(w.question, "Second") || !strings.Contains(w.question, "Codex") || w.chat.ctx.Err() != nil {
				t.Fatal("missing confirmation", w.question)
			}
			switch state {
			case "decline":
				typeText(w, "n")
				if w.chat.ctx.Err() != nil || len(w.chat.queue) != 2 {
					t.Fatal("decline changed request")
				}
				finishChat(t, w, false)
				return
			case "finished":
				finishChat(t, w, false)
				typeText(w, "y")
				if w.busy != "" || len(w.chat.queue) != 2 || len(w.history) != 2 {
					t.Fatal("stale confirmation sent")
				}
				return
			}
			typeText(w, "y")
			if w.chat.ctx.Err() == nil {
				t.Fatal("not interrupted")
			}
			if state == "change" {
				w.prefs.Models["codex"] = "other"
			}
			if state == "draft" {
				typeText(w, "unsent")
			}
			if state == "cancel" {
				keyboard(w, tcell.KeyEscape)
			}
			finishChat(t, w, false)
			if state == "send" || state == "menu" {
				if len(w.history) != 4 || !w.history[1].incomplete || w.history[2].body != "Second" || w.history[3].incomplete || len(w.chat.queue) != 1 || w.chat.queue[0].text != "First" || !w.chat.held {
					t.Fatal("incorrect send or queue order", len(w.history), w.queuedHint())
				}
			} else if len(w.history) != 2 || len(w.chat.queue) != 2 || !w.chat.held {
				t.Fatal("unreviewed change sent", w.queuedHint())
			}
		})
	}
}

func TestFollowupQueueMenuControls(t *testing.T) {
	w := queueTwo(t)
	sendFollowupText(w, "/queue")
	typeText(w, "p")
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if !strings.Contains(screenText(s), "Resume") || !w.chat.held {
		t.Fatal("no resume action", screenText(s))
	}
	typeText(w, "p")
	if w.chat.held || w.menu != "" {
		t.Fatal("resume should return to chat")
	}
	finishChat(t, w, false)
	if len(w.history) != 6 {
		t.Fatal("resume while busy lost messages")
	}
}

func TestFollowupEditLocksQueueUntilRestored(t *testing.T) {
	w := queueTwo(t)
	sendFollowupText(w, "Third")
	sendFollowupText(w, "/queue list")
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "Third" {
		t.Fatal("wrong edit")
	}
	keyboard(w, tcell.KeyCtrlP)
	for _, row := range w.options() {
		if row.label == "Queued follow-ups" {
			t.Fatal("queue can be shortened behind an active edit")
		}
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyEscape)
	if len(w.chat.queue) != 3 || w.chat.queue[2].text != "Third" {
		t.Fatal("edit lost original index")
	}
	finishChat(t, w, true)
}

func TestFollowupRecheckAfterEdit(t *testing.T) {
	for _, reason := range []string{"model", "review"} {
		t.Run(reason, func(t *testing.T) {
			w := queueTwo(t)
			keyboard(w, tcell.KeyCtrlY)
			finishChat(t, w, false)
			if reason == "model" {
				w.prefs.Models["codex"] = "different"
			} else {
				w.proposal = proposal{kind: "ferro-action", body: "check"}
			}
			keyboard(w, tcell.KeyEnter)
			if w.busy != "" || w.draft.text() != "First" || !strings.Contains(w.notice, reason) {
				t.Fatal("edit bypassed change", w.notice)
			}
			keyboard(w, tcell.KeyEscape)
			if len(w.chat.queue) != 2 || !w.chat.held {
				t.Fatal("follow-up dropped")
			}
		})
	}
}

func TestFollowupCtrlCAbortsPendingCorrection(t *testing.T) {
	w := queueTwo(t)
	sendFollowupText(w, "/queue now")
	typeText(w, "y")
	keyboard(w, tcell.KeyCtrlC)
	finishChat(t, w, false)
	if len(w.history) != 2 || len(w.chat.queue) != 2 || !w.chat.held {
		t.Fatal("Ctrl+C still sent the correction")
	}
}

func TestFollowupPauseMessageFitsAndAppearsOnce(t *testing.T) {
	w := queueTwo(t)
	sendFollowupText(w, "/queue pause")
	finishChat(t, w, false)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if strings.Count(screenText(s), "/queue resume") != 1 {
		t.Fatal("repeated paused notice", screenText(s))
	}
	sendFollowupText(w, "/queue list")
	w.paint(s)
	if !strings.Contains(screenText(s), "s Send now") {
		t.Fatal("missing narrow send action")
	}
}

func TestFollowupCompletionsTrackQueue(t *testing.T) {
	w := queueTwo(t)
	typeText(w, "/queue p")
	rows, _ := w.completions()
	if len(rows) != 1 || rows[0].label != "/queue pause" {
		t.Fatal("missing pause completion")
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "/queue r")
	rows, _ = w.completions()
	if len(rows) != 1 || rows[0].label != "/queue resume" {
		t.Fatal("missing resume completion")
	}
	keyboard(w, tcell.KeyCtrlU)
	finishChat(t, w, false)
}

func TestFollowupEditingPreservesInterruptedRequest(t *testing.T) {
	w := queueTwo(t)
	finishChat(t, w, true)
	sendFollowupText(w, "/queue")
	keyboard(w, tcell.KeyEnter)
	typeText(w, " corrected")
	keyboard(w, tcell.KeyCtrlY)
	if w.confirm != nil || w.draft.text() != "First corrected" || w.chat.failed == nil {
		t.Fatal("retry displaced a queue edit")
	}
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlY)
	if w.draft.text() != "Start" || len(w.chat.queue) != 2 || w.chat.failed != nil {
		t.Fatal("interrupted draft not recovered")
	}
}

func TestFollowupPauseReasonFitsNarrowChat(t *testing.T) {
	w := queueTwo(t)
	w.prefs.Mode = "Read only"
	finishChat(t, w, false)
	s := composerScreen(t, 40, 14)
	w.paint(s)
	if text := screenText(s); !strings.Contains(text, "policy changed") || !strings.Contains(text, "/queue") {
		t.Fatal("paused reason clipped", text)
	}
}

func TestFollowupPauseRemovesStaleNotice(t *testing.T) {
	w := queueTwo(t)
	w.prefs.Mode = "Read only"
	finishChat(t, w, false)
	if strings.Contains(w.notice, "Queued") {
		t.Fatal("stale status beside paused queue", w.notice)
	}
}
