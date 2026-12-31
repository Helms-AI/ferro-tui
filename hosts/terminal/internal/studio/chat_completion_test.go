package studio

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestChatCompletionModAndEscape(t *testing.T) {
	p, _ := fixtureMod(t)
	w := p.workspace
	typeText(w, "/mod gr")
	p.paint(p.screen)
	if got := screenText(p.screen); !strings.Contains(got, "/mod greeting") || !strings.Contains(got, "Greeting") {
		t.Fatal("missing installed Mod with description", got)
	}
	w.attachmentName, w.attachment = "Output", "local"
	keyboard(w, tcell.KeyEscape)
	p.paint(p.screen)
	if strings.Contains(screenText(p.screen), "/mod greeting") || w.draft.text() != "/mod gr" || w.attachment != "local" {
		t.Fatal("Escape lost attachment or draft")
	}
	typeText(w, "e")
	keyboard(w, tcell.KeyTab)
	if strings.TrimSpace(w.draft.text()) != "/mod greeting" || w.active().Pane != "chat" || w.busy != "" {
		t.Fatal("Tab should only fill draft", w.draft.text())
	}
	keyboard(w, tcell.KeyEnter)
	if w.active().Pane != "mod" {
		t.Fatal("completed Mod didn't open", w.notice)
	}
}

func TestChatCompletionCommands(t *testing.T) {
	p, _ := fixtureMod(t)
	w := p.workspace
	p.screen.SetSize(40, 14)
	typeText(w, "/nonesuch argument")
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "/nonesuch argument" || !strings.Contains(w.notice, "Unknown") {
		t.Fatal("unknown command lost", w.draft.text(), w.notice)
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "/h")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "/help") {
		t.Fatal(screenText(p.screen))
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyTab)
	if strings.TrimSpace(w.draft.text()) != "/history" {
		t.Fatal(w.draft.text())
	}
	w.draft.set("/help")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Shortcuts" {
		t.Fatal("valid typed command wasn't executed")
	}
}

func chatSources(t *testing.T, w *workspace) {
	t.Helper()
	for path, body := range map[string]string{"hello world.ferro": "first source", "main.ferro": "second source", ".hidden.ferro": "hidden source", "secrets.txt": "private source"} {
		if err := os.WriteFile(filepath.Join(w.dir, path), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("main.ferro", filepath.Join(w.dir, "link.ferro")); err != nil {
		t.Fatal(err)
	}
	w.refreshSources()
}

func TestChatFilesReviewAndSnapshot(t *testing.T) {
	p, _ := fixtureMod(t)
	w := p.workspace
	scriptedChat(t, w, "done", false)
	chatSources(t, w)
	w.attachmentName, w.attachment = "Output", "local output"
	typeText(w, "Explain 你好 @hell")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "hello world.ferro") {
		t.Fatal(screenText(p.screen))
	}
	keyboard(w, tcell.KeyTab)
	if strings.TrimSpace(w.draft.text()) != "Explain 你好 @\"hello world.ferro\"" {
		t.Fatal(w.draft.text())
	}
	typeText(w, " and @mai")
	keyboard(w, tcell.KeyTab)
	typeText(w, " with @main.ferro")
	draft := w.draft.text()
	keyboard(w, tcell.KeyEnter)
	if w.busy != "" || w.confirm == nil || !strings.Contains(w.question, "local output") || !strings.Contains(w.question, "first source") || strings.Count(w.question, "second source") != 1 || strings.Contains(w.question, "hidden source") {
		t.Fatal("missing file preview", w.notice, w.question)
	}
	p.screen.SetSize(40, 14)
	p.paint(p.screen)
	if got := screenText(p.screen); !strings.Contains(got, "hello world.ferro") || !strings.Contains(got, "main.ferro") {
		t.Fatal("approval must identify files without scrolling through system instructions")
	}
	typeText(w, "n")
	if w.draft.text() != draft || w.attachment != "local output" || w.busy != "" {
		t.Fatal("declining lost context")
	}
	keyboard(w, tcell.KeyEnter)
	if err := os.WriteFile(filepath.Join(w.dir, "main.ferro"), []byte("edited source"), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	if w.busy != "" || w.draft.text() != draft || w.attachment != "local output" || !strings.Contains(w.notice, "changed") {
		t.Fatal("changed file sent", w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "edited source") {
		t.Fatal(w.notice, w.question)
	}
	typeText(w, "y")
	finishChat(t, w, true)
	keyboard(w, tcell.KeyCtrlY)
	if w.draft.text() != draft || w.attachment != "local output" {
		t.Fatal("retry lost draft or context")
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "edited source") {
		t.Fatal("retry missing preview")
	}
}

func TestChatFilesRefuseMissingAndUnsafe(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, "done", false)
	chatSources(t, w)
	for _, s := range []string{"@missing.ferro", "@../main.ferro", "@.hidden.ferro", "@secrets.txt", "@link.ferro", "@\"hello world.ferro", "@"} {
		w.draft.set("inspect @main.ferro and " + s)
		keyboard(w, tcell.KeyEnter)
		if w.busy != "" || w.confirm != nil || !strings.HasSuffix(w.draft.text(), s) || w.notice == "" {
			t.Fatal(s, w.notice, w.draft.text())
		}
	}
}

func TestChatFilesComparisonConsent(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	chatSources(t, w)
	requests := make(chan agent.Request, 2)
	w.parallel.stream = func(_ context.Context, req agent.Request, emit func(string)) error {
		requests <- req
		emit("ok")
		return nil
	}
	w.draft.set("Explain @main.ferro")
	keyboard(w, tcell.KeyCtrlK)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "second source") || w.parallel.busy() {
		t.Fatal("missing recipient preview", w.notice, w.question)
	}
	preview := w.question
	typeText(w, "y")
	finishSideRequests(t, w)
	if len(requests) != 2 {
		t.Fatal("expected two requests")
	}
	for range 2 {
		if req := <-requests; !strings.Contains(preview, req.Prompt) || !strings.Contains(req.Prompt, "second source") {
			t.Fatal("preview mismatch")
		}
	}
}

func TestChatCompletionFooterAndMiddleOfDraft(t *testing.T) {
	w := fixture(t)
	chatSources(t, w)
	typeText(w, "Explain @ma, please")
	for range len(", please") {
		keyboard(w, tcell.KeyLeft)
	}
	if footer := w.footer(40); !strings.Contains(footer, "Tab Fill") || strings.Contains(footer, "Next") {
		t.Fatal("picker advertises wrong keys", footer)
	}
	keyboard(w, tcell.KeyTab)
	if w.draft.text() != "Explain @main.ferro, please" {
		t.Fatal("completion replaced adjacent text", w.draft.text())
	}
	if strings.Contains(w.footer(40), "Tab Fill") {
		t.Fatal("picker stayed open after filling a token")
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "/hel")
	keyboard(w, tcell.KeyEscape)
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "/hel")
	keyboard(w, tcell.KeyTab)
	if strings.TrimSpace(w.draft.text()) != "/help" {
		t.Fatal("dismissal survived a new draft", w.draft.text())
	}
}

func TestChatFilesComparisonRetryPreview(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	chatSources(t, w)
	w.parallel.stream = func(_ context.Context, req agent.Request, emit func(string)) error { return context.Canceled }
	w.draft.set("Explain @main.ferro")
	keyboard(w, tcell.KeyCtrlK)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	keyboard(w, tcell.KeyCtrlY)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.parallel.busy() || !strings.Contains(w.question, "second source") {
		t.Fatal("retried without reviewing contents", w.notice)
	}
	if err := os.WriteFile(filepath.Join(w.dir, "main.ferro"), []byte("edited source"), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	if w.parallel.busy() || w.parallel.session("codex").draft.text() != "Explain @main.ferro" || !strings.Contains(w.notice, "changed") {
		t.Fatal("stale file retried", w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "edited source") {
		t.Fatal("missing updated contents", w.notice)
	}
	typeText(w, "n")
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "plain text")
	keyboard(w, tcell.KeyEnter)
	if len(w.parallel.session("codex").request.files) != 0 {
		t.Fatal("removed file shared silently")
	}
	finishSideRequests(t, w)
}

func TestChatFilesSafeTextAndRevalidation(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, "done", false)
	chatSources(t, w)
	for path, body := range map[string]string{"large.ferro": strings.Repeat("a", 65537), "bad.ferro": "bad\x00data", "unsafe.ferro": "hidden\u202econtent", "invalid.ferro": "\xff\xfe"} {
		if err := os.WriteFile(filepath.Join(w.dir, path), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		w.draft.set("read @" + path)
		keyboard(w, tcell.KeyEnter)
		if w.confirm != nil || w.busy != "" || w.notice == "" || w.draft.text() != "read @"+path {
			t.Fatal("unsafe source accepted", path)
		}
	}
	w.draft.set("explain @ma")
	keyboard(w, tcell.KeyTab)
	if err := os.WriteFile(filepath.Join(w.dir, "main.ferro"), []byte("edited source"), 0600); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.busy != "" || !strings.Contains(w.notice, "changed") {
		t.Fatal("changed before review", w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "edited source") {
		t.Fatal("missing fresh preview", w.notice)
	}
	if err := os.Remove(filepath.Join(w.dir, "main.ferro")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("hello world.ferro", filepath.Join(w.dir, "main.ferro")); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	if w.busy != "" || !strings.Contains(w.notice, "changed") {
		t.Fatal("shared link replacement", w.notice)
	}
}

func TestChatCompletionNewFileAndAvailableHeight(t *testing.T) {
	p, _ := fixtureMod(t)
	w := p.workspace
	for i := range 26 {
		name := "part" + string(rune('a'+i)) + ".ferro"
		if err := os.WriteFile(filepath.Join(w.dir, name), []byte("body"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	typeText(w, "Compare @part")
	p.paint(p.screen)
	if shown := screenText(p.screen); !strings.Contains(shown, "parta.ferro") || !strings.Contains(shown, "partz.ferro") {
		t.Error("new files not visible in available space", strings.Count(shown, ".ferro"))
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "/save")
	keyboard(w, tcell.KeyTab)
	if strings.TrimSpace(w.draft.text()) != "/save" {
		t.Fatal("overwrote exact command", w.draft.text())
	}
}

func TestChatFilesRespectReviewOnSend(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, "done", false)
	chatSources(t, w)
	path := w.provider().Path
	script, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte(strings.Replace(string(script), "#!/bin/sh\n", "#!/bin/sh\n/bin/cat >request.txt\n", 1)), 0700); err != nil {
		t.Fatal(err)
	}
	w.draft.set("Email user@site.test about @@literal and @main.ferro.")
	keyboard(w, tcell.KeyEnter)
	preview := w.question
	if w.confirm == nil {
		t.Fatal(w.notice)
	}
	typeText(w, "y")
	finishChat(t, w, false)
	sent, err := os.ReadFile(filepath.Join(w.dir, "request.txt"))
	if err != nil || !strings.HasSuffix(preview, string(sent)) || !strings.Contains(string(sent), "second source") {
		t.Fatal("wrong request", err)
	}
	if strings.Contains(w.prompt("another question"), "second source") {
		t.Fatal("file contents leaked into later prompt")
	}
}
