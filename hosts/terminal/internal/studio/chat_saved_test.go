package studio

import (
	"github.com/gdamore/tcell/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveResumeOnlyExplicitConversation(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, publicAction, false)
	typeText(w, "Check this project")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	w.attachmentName, w.attachment = "local.ferro", "never write my attachment"
	w.history = append(w.history, turn{who: "You", body: "never write interrupted", incomplete: true}, turn{who: "Codex", body: "partial", incomplete: true})
	typeText(w, "/save-chat shipping")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "shipping") {
		t.Fatal("no save preview", w.notice)
	}
	typeText(w, "n")
	if _, err := os.Stat(filepath.Join(w.config, "conversations")); !os.IsNotExist(err) {
		t.Fatal("wrote without opt-in")
	}
	typeText(w, "/save-chat shipping")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	files, _ := filepath.Glob(filepath.Join(w.config, "conversations", "*", "*.json"))
	if len(files) != 1 {
		t.Fatal("no saved conversation", w.notice)
	}
	b := string(mustRead(t, files[0]))
	info, _ := os.Stat(files[0])
	if strings.Contains(b, "never write") || info.Mode().Perm() != 0600 {
		t.Fatal("persisted private state", info.Mode())
	}
	other := newWorkspace(t.TempDir(), w.config, "", defaults(), nil)
	other.menuAt("")
	scriptedChat(t, other, "ok", false)
	typeText(other, "/resume shipping")
	keyboard(other, tcell.KeyEnter)
	if other.confirm != nil || len(other.history) != 0 {
		t.Fatal("crossed project")
	}
	other.dir = w.dir
	typeText(other, "/resume")
	keyboard(other, tcell.KeyEnter)
	if other.menu != "Saved chats" || len(other.options()) != 1 {
		t.Fatal(other.menu, other.notice)
	}
	keyboard(other, tcell.KeyEnter)
	if other.confirm == nil {
		t.Fatal("silent history import")
	}
	typeText(other, "y")
	if len(other.history) != 2 || other.history[0].body != "Check this project" || other.busy != "" || other.proposal.kind != "" || !other.chat.requireReview || other.attachment != "" {
		t.Fatal("unexpected restore", other.notice, other.history)
	}
	other.pick("offline")
	if len(other.history) != 0 {
		t.Fatal("history crossed providers")
	}
	if err := os.WriteFile(files[0], []byte("invalid"), 0600); err != nil {
		t.Fatal(err)
	}
	other.pick("codex")
	typeText(other, "/resume shipping")
	keyboard(other, tcell.KeyEnter)
	if other.confirm != nil || len(other.history) != 0 || other.notice == "" {
		t.Fatal("accepted invalid save")
	}
}

func TestConcurrentChatReplaceRechecksDestination(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, "text", false)
	w.history = []turn{{who: "You", body: "first"}, {who: "Codex", body: "reply"}}
	w.saveConversation("one")
	typeText(w, "y")
	w.saveConversation("one")
	files, _ := filepath.Glob(filepath.Join(w.config, "conversations", "*", "one.json"))
	if w.confirm == nil || len(files) != 1 {
		t.Fatal("expected replace request", w.notice)
	}
	if err := os.WriteFile(files[0], []byte("newer save"), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	if string(mustRead(t, files[0])) != "newer save" {
		t.Fatal("overwrote changed destination")
	}
}

func TestApprovedSaveReplacesUnchangedChat(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, "text", false)
	w.history = []turn{{who: "You", body: "first"}, {who: "Codex", body: "reply"}}
	w.saveConversation("one")
	typeText(w, "y")
	w.history[0].body = "second"
	w.saveConversation("one")
	typeText(w, "y")
	history, err := w.readConversation("one")
	if err != nil || len(history) != 2 || history[0].body != "second" {
		t.Fatal("replace failed", w.notice, err)
	}
}
