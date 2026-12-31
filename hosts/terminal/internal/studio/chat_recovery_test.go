package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestInterruptedChatKeepsTextOutOfPromptsAndProposals(t *testing.T) {
	for _, reason := range []string{"failed", "canceled"} {
		t.Run(reason, func(t *testing.T) {
			w := fixture(t)
			w.prefs.Mode = "Auto edit"
			path := filepath.Join(w.dir, "main.ferro")
			if err := os.WriteFile(path, []byte(initialText), 0600); err != nil {
				t.Fatal(err)
			}
			w.history = []turn{{who: "You", body: "previous success"}, {who: "Codex", body: "previous answer"}}
			scriptedChat(t, w, "unfinished answer\n"+proposedText, reason == "failed")
			w.draft.set("   explain this\nchange please   ")
			w.attachText("main.ferro", "snapshot for this request")
			keyboard(w, tcell.KeyEnter)
			finishChat(t, w, reason == "canceled")
			checkFile(t, path, initialText)
			if w.proposal.kind != "" || w.confirm != nil {
				t.Error("interrupted response produced a proposal")
			}
			screen := composerScreen(t, 88, 32)
			w.paint(screen)
			shown := screenText(screen)
			if !strings.Contains(shown, "unfinished answer") || !strings.Contains(shown, "Incomplete") {
				t.Errorf("missing interrupted response\n%s", shown)
			}
			prompt := w.prompt("new query")
			if !strings.Contains(prompt, "previous answer") || strings.Contains(prompt, "explain this") || strings.Contains(prompt, "unfinished answer") || strings.Contains(prompt, "snapshot for this request") {
				t.Errorf("failed request entered next prompt\n%s", prompt)
			}
			if !w.chatRetryAvailable() || !strings.Contains(shown, "Ctrl+Y Restore") {
				t.Fatal("missing retry")
			}
			keyboard(w, tcell.KeyCtrlY)
			if w.draft.text() != "   explain this\nchange please   " || w.attachment != "snapshot for this request" || w.attachmentName != "main.ferro" || w.busy != "" || w.confirm != nil || w.chatRetryAvailable() {
				t.Fatal("must restore exact draft and attachment without sending")
			}
		})
	}
}

func TestRetryChatProtectsNewerDraftOrAttachment(t *testing.T) {
	for _, newer := range []string{"draft", "attachment"} {
		t.Run(newer, func(t *testing.T) {
			w, _ := hunkFixture(t, "Review")
			scriptedChat(t, w, "partial result\n"+publicAction, true)
			w.draft.set("/layout show compiler errors")
			keyboard(w, tcell.KeyEnter)
			if newer == "draft" {
				w.draft.set("working draft")
			} else {
				w.attachText("next.ferro", "working attachment")
			}
			finishChat(t, w, false)
			originalDraft, name, data := w.draft.text(), w.attachmentName, w.attachment
			if w.confirm != nil || w.proposal.kind != "diff" || w.edits.pending == nil {
				t.Fatal("incomplete answer touched pending edit")
			}
			keyboard(w, tcell.KeyCtrlP)
			typeText(w, "Restore interrupted request")
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || !strings.Contains(w.question, "Replace") {
				t.Fatal("must ask before overwriting newer work")
			}
			typeText(w, "n")
			if w.draft.text() != originalDraft || w.attachmentName != name || w.attachment != data || !w.chatRetryAvailable() {
				t.Fatal("decline lost newer work or retry")
			}
			keyboard(w, tcell.KeyCtrlY)
			typeText(w, "y")
			if w.draft.text() != "/layout show compiler errors" || w.attachmentName != "" || w.attachment != "" || w.active().Pane != "chat" || w.busy != "" || w.chatRetryAvailable() {
				t.Fatal("retry changed command or sent automatically")
			}
		})
	}
}

func TestRetryChatDoesNotCrossConversations(t *testing.T) {
	for _, action := range []string{"new", "agent", "succeeded"} {
		t.Run(action, func(t *testing.T) {
			w := fixture(t)
			scriptedChat(t, w, "", true)
			w.draft.set("failed input")
			w.attachText("local.ferro", "private attachment")
			keyboard(w, tcell.KeyEnter)
			finishChat(t, w, false)
			if !w.chatRetryAvailable() {
				t.Fatal("missing retry without partial output")
			}
			switch action {
			case "new":
				w.clear()
			case "agent":
				w.pick("offline")
			case "succeeded":
				scriptedChat(t, w, "fresh answer", false)
				w.draft.set("another request")
				keyboard(w, tcell.KeyEnter)
				finishChat(t, w, false)
			}
			w.retryChat()
			if w.chatRetryAvailable() || w.attachment != "" || w.draft.text() != "" || strings.Contains(w.prompt("next"), "failed input") {
				t.Fatal("prior failed request carried over")
			}
		})
	}
}
