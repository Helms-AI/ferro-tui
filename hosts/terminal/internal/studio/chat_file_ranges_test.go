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

func rangeSources(t *testing.T, w *workspace) {
	t.Helper()
	chatSources(t, w)
	for name, body := range map[string]string{
		"hello world.ferro": "before-file\nselected-quoted\nafter-file",
		"main.ferro":        "before-marker\r\n\tselected-二\r\nselected-three\r\nafter-marker\r\n",
		"empty.ferro":       "",
	} {
		if err := os.WriteFile(filepath.Join(w.dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	w.refreshSources()
}

func rangePane(t *testing.T) *workspace {
	t.Helper()
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.prefs.Agent = "codex"
	w.compareAgents()
	w.focus = 1
	w.parallel.stream = func(_ context.Context, req agent.Request, emit func(string)) error { emit("ok"); return nil }
	rangeSources(t, w)
	return w
}

func TestPreviewLineRangeAndRetry(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, "done", false)
	rangeSources(t, w)
	const draft = "read @main.ferro:2-3, again @main.ferro:2-3 and @\"hello world.ferro\":2."
	w.draft.set(draft)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "+ main.ferro:2-3 ·") || !strings.Contains(w.question, "+ hello world.ferro:2 ·") || !strings.Contains(w.question, "\tselected-二\r\nselected-three\r\n") || strings.Count(w.question, "selected-three") != 1 || !strings.Contains(w.question, "selected-quoted") || strings.Contains(w.question, "before-marker") || strings.Contains(w.question, "after-marker") || strings.Contains(w.question, "before-file") || strings.Contains(w.question, "after-file") {
		t.Fatal("wrong excerpt", w.notice)
	}
	typeText(w, "y")
	finishChat(t, w, true)
	keyboard(w, tcell.KeyCtrlY)
	if w.draft.text() != draft {
		t.Fatal("lost retry")
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "selected-three") || strings.Contains(w.question, "after-marker") {
		t.Fatal("wrong retry preview")
	}
	if err := os.WriteFile(filepath.Join(w.dir, "main.ferro"), []byte("new\r\n\tselected-二\r\nselected-three\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	if w.busy != "" || w.draft.text() != draft || !strings.Contains(w.notice, "changed") {
		t.Fatal("modified file accepted", w.notice)
	}
}

func TestRangeRejectsInvalidWithoutWholeFileFallback(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, "done", false)
	rangeSources(t, w)
	for _, ref := range []string{"main.ferro:", "main.ferro:0", "main.ferro:3-2", "main.ferro:2-", "main.ferro:2-9999999999999999999999999", "main.ferro:2:4", "main.ferro:-1", "main.ferro:1-2-3", "main.ferro:5", "main.ferro:1-5", "main.ferro:many", "empty.ferro:1", "link.ferro:1", "../main.ferro:1", ".hidden.ferro:1", "secrets.txt:1", "\"hello world.ferro\":-2"} {
		w.draft.set("inspect @" + ref)
		keyboard(w, tcell.KeyEnter)
		if w.busy != "" || w.confirm != nil || w.notice == "" || w.draft.text() != "inspect @"+ref {
			t.Fatal("accepted invalid range", ref, w.notice)
		}
	}
}

func TestSideFilePickerAndExactPrompt(t *testing.T) {
	w := rangePane(t)
	s := w.parallel.session("claude")
	requests := make(chan agent.Request, 1)
	w.parallel.stream = func(_ context.Context, req agent.Request, emit func(string)) error {
		requests <- req
		emit("done")
		return nil
	}
	w.draft.set("main draft")
	typeText(w, "Explain @hello")
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "hello world.ferro") || !strings.Contains(w.footer(40), "Tab Fill") {
		t.Fatal("side picker missing", screenText(screen))
	}
	keyboard(w, tcell.KeyTab)
	if s.draft.text() != "Explain @\"hello world.ferro\" " || w.draft.text() != "main draft" || w.active().Agent != "claude" {
		t.Fatal("wrong completion", s.draft.text(), w.active().Agent)
	}
	typeText(w, "and @mai")
	keyboard(w, tcell.KeyTab)
	typeText(w, "and @main.ferro")
	draft := s.draft.text()
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || w.parallel.busy() || !strings.HasPrefix(w.question, "To Claude Code\n") || strings.Count(w.question, "selected-二") != 1 {
		t.Fatal("missing approval", w.notice)
	}
	typeText(w, "n")
	if s.draft.text() != draft || len(requests) != 0 {
		t.Fatal("decline lost draft or sent data")
	}
	keyboard(w, tcell.KeyEnter)
	preview := w.question
	typeText(w, "y")
	finishSideRequests(t, w)
	if len(requests) != 1 {
		t.Fatal("no request")
	}
	req := <-requests
	if !strings.HasSuffix(preview, req.Prompt) || req.Provider.ID != "claude" || s.draft.text() != "" || w.draft.text() != "main draft" {
		t.Fatal("sent unexpected prompt")
	}
	typeText(w, "next question")
	keyboard(w, tcell.KeyEnter)
	finishSideRequests(t, w)
	if len(requests) != 1 || strings.Contains((<-requests).Prompt, "selected-二") {
		t.Fatal("carried files into next turn")
	}
}

func TestSideChangedFileAndRetry(t *testing.T) {
	w := rangePane(t)
	s := w.parallel.session("claude")
	w.parallel.stream = func(context.Context, agent.Request, func(string)) error { return context.Canceled }
	typeText(w, "explain @mai")
	keyboard(w, tcell.KeyTab)
	path := filepath.Join(w.dir, "main.ferro")
	if err := os.WriteFile(path, []byte("changed-before\nother\n"), 0600); err != nil {
		t.Fatal(err)
	}
	keyboard(w, tcell.KeyEnter)
	if w.parallel.busy() || w.confirm != nil || !strings.Contains(w.notice, "changed") {
		t.Fatal("ignored selection revision", w.notice)
	}
	s.draft.set("explain @main.ferro:1")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "changed-before") || strings.Contains(w.question, "other\n") {
		t.Fatal("wrong side excerpt", w.notice)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	keyboard(w, tcell.KeyCtrlY)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "changed-before") {
		t.Fatal("retry did not ask for consent")
	}
	if err := os.WriteFile(path, []byte("changed-after\nother\n"), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	if w.parallel.busy() || !strings.Contains(w.notice, "changed") || s.draft.text() != "explain @main.ferro:1" {
		t.Fatal("stale retry accepted", w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "changed-after") {
		t.Fatal("updated preview not available", w.notice)
	}
	typeText(w, "n")
	s.draft.set("inspect @.hidden.ferro:1")
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil || w.parallel.busy() || w.notice == "" {
		t.Fatal("accepted a hidden path")
	}
}

func TestComparisonRangeAndRetry(t *testing.T) {
	w := rangePane(t)
	w.askAgents()
	w.query.set("compare @main.ferro:2")
	w.parallel.stream = func(context.Context, agent.Request, func(string)) error { return context.Canceled }
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "To Codex, Claude Code") || !strings.Contains(w.question, "selected-二") || strings.Contains(w.question, "selected-three") {
		t.Fatal("missing shared range preview", w.notice)
	}
	typeText(w, "y")
	finishSideRequests(t, w)
	keyboard(w, tcell.KeyCtrlY)
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.HasPrefix(w.question, "To Codex\n") || !strings.Contains(w.question, "selected-二") || strings.Contains(w.question, "selected-three") {
		t.Fatal("wrong retry recipients or range", w.notice)
	}
}

func TestSideGuardProviderAndDraftDuringFilePreview(t *testing.T) {
	for _, change := range []string{"provider", "draft", "model", "effort", "context"} {
		t.Run(change, func(t *testing.T) {
			w := rangePane(t)
			s := w.parallel.session("claude")
			typeText(w, "question @main.ferro")
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil {
				t.Fatal("did not request consent")
			}
			switch change {
			case "provider":
				w.agents[1].Path = "/changed/claude"
			case "draft":
				s.draft.set("different prompt")
			case "model":
				w.prefs.Models["claude"] = "changed-model"
			case "effort":
				w.prefs.Efforts = map[string]string{"claude": "High"}
			case "context":
				s.history = []turn{{who: "You", body: "changed context"}}
			}
			typeText(w, "y")
			if w.parallel.busy() || s.draft.text() == "" || !strings.Contains(w.notice, "changed") {
				t.Fatal("stale send", w.notice)
			}
		})
	}
}

func TestRangeCompletionPreservesSuffix(t *testing.T) {
	w := fixture(t)
	rangeSources(t, w)
	w.draft.set("Read @main.ferro:2")
	if strings.Contains(w.footer(40), "Keep typing") {
		t.Error("range reported as missing file")
	}
	for range 3 {
		keyboard(w, tcell.KeyLeft)
	}
	keyboard(w, tcell.KeyTab)
	if w.draft.text() != "Read @main.ferro:2" {
		t.Fatal("removed line range", w.draft.text())
	}
}

func TestRangeAfterTabCompletion(t *testing.T) {
	for _, path := range []string{"mai", "hello"} {
		w := rangePane(t)
		typeText(w, "examine @"+path)
		keyboard(w, tcell.KeyTab)
		typeText(w, ":2")
		keyboard(w, tcell.KeyEnter)
		if w.confirm == nil || !strings.Contains(w.question, ".ferro:2 ·") || strings.Contains(w.question, "after-") || strings.Contains(w.question, "before-") {
			t.Fatal("Tab then :2 must share only line 2", path, w.notice)
		}
	}
}
