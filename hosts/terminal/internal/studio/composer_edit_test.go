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

func draftFixture(t *testing.T, mode string) (*workspace, *editor) {
	t.Helper()
	w := requestFixture(t, "codex")
	switch mode {
	case "agent":
		w.layout = node{Pane: "agent", Agent: "codex"}
		return w, &w.parallel.session("codex").draft
	case "comparison":
		keyboard(w, tcell.KeyCtrlK)
		return w, &w.query
	}
	return w, &w.draft
}

func pasteDraft(w *workspace, value string) {
	w.pasting = true
	for _, r := range value {
		switch r {
		case '\t':
			keyboard(w, tcell.KeyTab)
		case '\n':
			keyboard(w, tcell.KeyEnter)
		default:
			w.key(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
		}
	}
	w.pasting = false
}
func altDraft(w *workspace, key tcell.Key, r rune) { w.key(tcell.NewEventKey(key, r, tcell.ModAlt)) }

func TestDraftKeepsCodeWhitespace(t *testing.T) {
	const body = "\tbuild:\n\t\tmake test\n  "
	for _, mode := range []string{"chat", "agent", "comparison"} {
		t.Run(mode, func(t *testing.T) {
			w, e := draftFixture(t, mode)
			defer w.parallel.stop()
			var sent string
			path := filepath.Join(t.TempDir(), "request")
			if mode == "chat" {
				script := filepath.Join(t.TempDir(), "codex")
				t.Setenv("CHAT_STDIN", path)
				if err := os.WriteFile(script, []byte("#!/bin/sh\n/bin/cat > \"$CHAT_STDIN\"\necho '{\"type\":\"item.completed\",\"item\":{\"type\":\"agent_message\",\"text\":\"OK\"}}'\n"), 0700); err != nil {
					t.Fatal(err)
				}
				w.agents[0].Path = script
			} else {
				w.parallel.stream = func(ctx context.Context, req agent.Request, emit func(string)) error {
					sent = req.Prompt
					emit("done")
					return nil
				}
			}
			pasteDraft(w, body)
			if got := e.text(); got != body {
				t.Errorf("changed tabs in editor: %q", got)
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "chat" {
				finishChat(t, w, false)
				sent = string(mustRead(t, path))
				if w.history[0].body != body {
					t.Error("chat history trimmed")
				}
			} else {
				if mode == "comparison" {
					if w.confirm == nil || !strings.Contains(w.question, body) {
						t.Error("preview changed indents")
					}
					typeText(w, "y")
				}
				finishSideRequests(t, w)
			}
			if !strings.HasSuffix(sent, "User:\n"+body+"\n") {
				t.Fatal("changed indentation on submit")
			}
		})
	}
}
func TestDraftTabLayoutAndMovement(t *testing.T) {
	w, e := draftFixture(t, "chat")
	screen := composerScreen(t, 40, 14)
	e.set("1234\n\t界")
	w.paint(screen)
	x, y, _ := screen.GetCursor()
	if x != 16 || !strings.Contains(strings.Split(screenText(screen), "\n")[y], "    界") {
		t.Errorf("tab rendered at column %d", x)
	}
	keyboard(w, tcell.KeyUp)
	if e.pos != 4 {
		t.Fatal("wrong vertical goal", e.pos)
	}
	keyboard(w, tcell.KeyDown)
	if e.pos != len(e.runes) {
		t.Fatal("tab width changed vertical goal")
	}
	e.set(strings.Repeat("m", 25) + "\tx")
	w.paint(screen)
	x, y, _ = screen.GetCursor()
	if x != 15 || !strings.Contains(strings.Split(screenText(screen), "\n")[y], "    x") {
		t.Fatal("soft wrap split tab", x)
	}
}
func TestDraftRecallPreservesCursorAndOriginal(t *testing.T) {
	w, e := draftFixture(t, "chat")
	w.history = []turn{{who: "You", body: "first question"}, {who: "Codex", body: "answer"}}
	e.set("my unsent draft")
	keyboard(w, tcell.KeyLeft)
	want := e.pos
	keyboard(w, tcell.KeyUp)
	keyboard(w, tcell.KeyLeft)
	keyboard(w, tcell.KeyHome)
	altDraft(w, tcell.KeyRune, 'f')
	keyboard(w, tcell.KeyDown)
	if e.text() != "my unsent draft" || e.pos != want {
		t.Fatal("lost original draft after navigation", e.text(), e.pos)
	}
	keyboard(w, tcell.KeyUp)
	typeText(w, "!")
	keyboard(w, tcell.KeyDown)
	if e.text() != "first question!" {
		t.Fatal("discarded edit to recalled question", e.text())
	}
}
func TestDraftWordEdits(t *testing.T) {
	for _, mode := range []string{"chat", "agent", "comparison"} {
		t.Run(mode, func(t *testing.T) {
			w, e := draftFixture(t, mode)
			const lead = "école\n👩‍🔬 "
			e.set(lead + "中文")
			altDraft(w, tcell.KeyRune, 'b')
			if string(e.runes[:e.pos]) != lead {
				t.Fatal("Alt+B", e.text(), e.pos)
			}
			altDraft(w, tcell.KeyRune, 'f')
			if e.pos != len(e.runes) {
				t.Fatal("Alt+F")
			}
			altDraft(w, tcell.KeyBackspace2, 0)
			if e.text() != lead {
				t.Fatal("word deletion", e.text())
			}
			altDraft(w, tcell.KeyLeft, 0)
			if string(e.runes[:e.pos]) != "école\n" {
				t.Fatal("split grapheme", e.pos)
			}
			altDraft(w, tcell.KeyRight, 0)
			if string(e.runes[:e.pos]) != "école\n👩‍🔬" {
				t.Fatal("forward split", e.pos)
			}
			keyboard(w, tcell.KeyHome)
			altDraft(w, tcell.KeyRune, 'd')
			if e.text() != "\n👩‍🔬 " {
				t.Fatal("forward deletion", e.text())
			}
			altDraft(w, tcell.KeyDelete, 0)
			if e.text() != " " {
				t.Fatal("multiline delete", e.text())
			}
		})
	}
}
func TestDraftUndoAndRedo(t *testing.T) {
	for _, mode := range []string{"chat", "agent", "comparison"} {
		t.Run(mode, func(t *testing.T) {
			w, e := draftFixture(t, mode)
			e.set("before after")
			keyboard(w, tcell.KeyLeft)
			start := e.pos
			pasteDraft(w, "hello\n世界")
			edited, pos := e.text(), e.pos
			keyboard(w, tcell.KeyCtrlU)
			keyboard(w, tcell.KeyCtrlZ)
			if e.text() != edited || e.pos != pos {
				t.Fatal("clear not undoable", e.text(), e.pos)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if e.text() != "before after" || e.pos != start {
				t.Fatal("paste not atomic", e.text(), e.pos)
			}
			altDraft(w, tcell.KeyRune, 'y')
			if e.text() != edited || e.pos != pos {
				t.Fatal("redo did not restore paste")
			}
			altDraft(w, tcell.KeyBackspace, 0)
			keyboard(w, tcell.KeyCtrlZ)
			if e.text() != edited {
				t.Fatal("word deletion was not undoable")
			}
			typeText(w, "x")
			want := e.text()
			altDraft(w, tcell.KeyRune, 'y')
			if e.text() != want {
				t.Fatal("typing did not invalidate redo")
			}
			e.set("fresh")
			keyboard(w, tcell.KeyCtrlZ)
			if e.text() != "fresh" {
				t.Fatal("undo crossed draft reset")
			}
		})
	}
}

func TestDraftUndoBounded(t *testing.T) {
	w, e := draftFixture(t, "chat")
	for i := 0; i < 40; i++ {
		typeText(w, "notes")
		keyboard(w, tcell.KeyCtrlU)
	}
	for i := 0; i < 32; i++ {
		keyboard(w, tcell.KeyCtrlZ)
		if got := e.text(); got != []string{"notes", ""}[i%2] {
			t.Fatal("undo count", i+1, got)
		}
	}
	keyboard(w, tcell.KeyCtrlZ)
	if e.text() != "" {
		t.Fatal("kept more than 32 edits")
	}
}

func TestDraftTerminalKeys(t *testing.T) {
	for _, backspace := range []string{"\x1b\x7f", "\x1b\x08"} {
		w, e := draftFixture(t, "chat")
		events := make(chan tcell.Event, 80)
		processor := tcell.NewInputProcessor(events)
		scan := func(keys string) {
			processor.ScanUTF8([]byte(keys))
			for len(events) > 0 {
				if k, ok := (<-events).(*tcell.EventKey); ok {
					w.key(k)
				}
			}
		}
		scan("one two\x1bb")
		if e.pos != 4 {
			t.Error("Alt+B", e.pos)
		}
		scan("\x1bf" + backspace)
		if e.text() != "one " {
			t.Errorf("%q left %q", backspace, e.text())
		}
		scan("\x1a")
		if e.text() != "one two" {
			t.Error("Ctrl+Z", e.text())
		}
		scan("\x1by")
		if e.text() != "one " {
			t.Error("Alt+Y", e.text())
		}
	}
}

func TestDraftRedoNeverApproves(t *testing.T) {
	w, e := draftFixture(t, "chat")
	typeText(w, "notes")
	keyboard(w, tcell.KeyCtrlZ)
	approved := false
	w.ask("Allow once?", func() { approved = true })
	altDraft(w, tcell.KeyRune, 'y')
	if approved || w.confirm == nil || e.text() != "" {
		t.Fatal("redo must not answer a confirmation")
	}
	typeText(w, "y")
	if !approved {
		t.Fatal("plain y must still approve")
	}
}

func TestDraftPickerRecoversAfterVerticalMotion(t *testing.T) {
	w, e := draftFixture(t, "chat")
	w.history = []turn{{who: "You", body: "first\nsecond"}}
	typeText(w, "unsent")
	keyboard(w, tcell.KeyLeft)
	keyboard(w, tcell.KeyCtrlR)
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyUp)
	keyboard(w, tcell.KeyDown)
	if e.text() != "first\nsecond" || e.pos != len(e.runes) {
		t.Fatal("picker interrupted multiline cursor motion")
	}
	keyboard(w, tcell.KeyDown)
	if e.text() != "unsent" || e.pos != 5 {
		t.Fatal("picker lost draft after moving between lines")
	}
	keyboard(w, tcell.KeyCtrlZ)
	if e.text() != "" {
		t.Fatal("picker lost draft undo history")
	}
}
