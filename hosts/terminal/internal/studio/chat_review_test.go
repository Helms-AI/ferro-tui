package studio

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

const publicAction = "```ferro-action\ncheck\n```"

// Run the real event decoder against a local executable with fixed output.
func scriptedChat(t *testing.T, w *workspace, answer string, fail bool) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "codex")
	event, err := json.Marshal(testEvent{"item.completed", testMessage{"agent_message", answer}})
	if err != nil {
		t.Fatal(err)
	}
	program := "#!/bin/sh\n/bin/cat <<'REPLY'\n" + string(event) + "\nREPLY\n"
	if fail {
		program += "exit 1\n"
	}
	if err := os.WriteFile(path, []byte(program), 0700); err != nil {
		t.Fatal(err)
	}
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex", Path: path}}
	w.prefs.Agent = "codex"
}

func finishChat(t *testing.T, w *workspace, stop bool) {
	t.Helper()
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	if w.busy == "" {
		t.Fatal("chat never started", w.notice)
	}
	for w.busy != "" {
		select {
		case u := <-w.updates:
			if stop && u.done {
				// Cover Esc after the CLI finished but before the last event was handled.
				keyboard(w, tcell.KeyEscape)
			}
			w.receive(u)
		case <-timer.C:
			t.Fatal("chat never finished")
		}
	}
}

func TestChatFollowUpPreservesSelectionsAndSnapshot(t *testing.T) {
	w, path := hunkFixture(t, "Review")
	keyboard(w, tcell.KeyF6)
	typeText(w, " ")
	keyboard(w, tcell.KeyRight)
	keyboard(w, tcell.KeyEscape)
	scriptedChat(t, w, "Only change the final line.", false)
	typeText(w, "Why change this?")
	keyboard(w, tcell.KeyEnter)
	if w.edits.pending == nil {
		t.Error("sending a follow-up removed the edit")
	}
	finishChat(t, w, false)
	for _, reply := range []string{"Plain prose", proposedText, "```diff\ninvalid\n```", publicAction + "\n" + proposedText, "```ferro-action\nprivate.example\n```"} {
		w.answer(reply)
		if w.edits.pending == nil || w.proposal.kind != "diff" || w.edits.pending.index != 1 || w.edits.pending.review.Count() != 1 || w.confirm != nil {
			t.Fatalf("follow-up lost pending review: %q", reply)
		}
	}
	changed := strings.ReplaceAll(initialText, "untouched", "user edit")
	if err := os.WriteFile(path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	w.answer(proposedText)
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	if w.confirm != nil || !strings.Contains(w.notice, "changed") {
		t.Fatalf("follow-up refreshed the file snapshot: %s", w.notice)
	}
	checkFile(t, path, changed)
}

func TestChatReplacementRequiresConsentAndSeparateReview(t *testing.T) {
	w, path := hunkFixture(t, "Review")
	keyboard(w, tcell.KeyF6)
	typeText(w, " ")
	keyboard(w, tcell.KeyEscape)
	scriptedChat(t, w, publicAction, false)
	typeText(w, "Suggest a check")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	if w.confirm == nil || !strings.Contains(w.question, "Replace") || w.proposal.kind != "diff" {
		t.Fatal("replacement must ask before discarding an existing edit", w.question)
	}
	typeText(w, "n")
	if w.edits.pending == nil || w.edits.pending.review.Count() != 1 {
		t.Fatal("declining replacement lost selection")
	}
	w.answer(publicAction)
	typeText(w, "y")
	if w.proposal.kind != "ferro-action" || w.edits.pending != nil || w.busy != "" {
		t.Fatal("replacement must only prepare the new review")
	}
	w.prefs.Mode = "Auto edit"
	w.answer(proposedText)
	checkFile(t, path, initialText)
	if w.confirm == nil || w.proposal.kind != "ferro-action" {
		t.Fatal("auto edit bypassed a conflict")
	}
	typeText(w, "y")
	checkFile(t, path, initialText)
	if w.proposal.kind != "diff" || w.edits.pending == nil {
		t.Fatal("expected a pending manual review")
	}
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "main.ferro") {
		t.Fatal("expected scoped manual approval")
	}
	typeText(w, "y")
	checkFile(t, path, "// extra\n"+strings.ReplaceAll(initialText, "old", "new"))
}

func TestChatAgentHandoffAlwaysRequiresReview(t *testing.T) {
	w := fixture(t)
	w.prefs.Mode = "Auto edit"
	path := filepath.Join(w.dir, "main.ferro")
	if err := os.WriteFile(path, []byte(initialText), 0600); err != nil {
		t.Fatal(err)
	}
	scriptedChat(t, w, proposedText, false)
	w.attachmentName, w.attachment = "Claude Code answer", proposedText
	typeText(w, "Check this suggestion")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	checkFile(t, path, initialText)
	if w.proposal.kind != "diff" || w.edits.pending == nil || w.confirm != nil {
		t.Fatal("handed-off edit needs manual review")
	}
}

func TestChatProposalWaitsForOpenApproval(t *testing.T) {
	w, _ := hunkFixture(t, "Review")
	w.ask("Original approval?", func() { t.Fatal("wrong approval") })
	w.answer(publicAction)
	if w.question != "Original approval?" || w.proposal.kind != "diff" {
		t.Fatal("response changed an active approval")
	}
	keyboard(w, tcell.KeyEscape)
	if w.confirm == nil || !strings.Contains(w.question, "Replace") {
		t.Fatal("missing deferred replacement prompt")
	}
	typeText(w, "y")
	if w.proposal.kind != "ferro-action" || w.edits.pending != nil {
		t.Fatal("expected new manual review")
	}
}
