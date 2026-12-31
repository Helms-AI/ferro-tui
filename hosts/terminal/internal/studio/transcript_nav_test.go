package studio

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func highlightedText(s tcell.SimulationScreen) string {
	cells, _, _ := s.GetContents()
	var b strings.Builder
	for _, cell := range cells {
		_, _, flags := cell.Style.Decompose()
		if flags&tcell.AttrReverse != 0 {
			b.WriteString(string(cell.Runes))
		}
	}
	return b.String()
}

func TestTranscriptFindCyclesBothRolesAcrossWrapping(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "chat"}
	w.history = []turn{{who: "You", body: "What is a North Star?"}, {who: "Codex", body: strings.Repeat("filler\n", 15) + "I recommend selecting a primary **north** star for each team."}, {who: "You", body: "thanks"}, {who: "Codex", body: "okay"}}
	typeText(w, "do not send")
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	keyboard(w, tcell.KeyPgUp)
	w.paint(screen)
	initial := screenText(screen)
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "NORTH STAR")
	w.paint(screen)
	if !strings.Contains(screenText(screen), "1/2") || highlightedText(screen) != "North Star" {
		t.Fatalf("prompt not highlighted %q\n%s", highlightedText(screen), screenText(screen))
	}
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "2/2") || highlightedText(screen) != "north star" {
		t.Fatalf("reply not highlighted across wrapping %q\n%s", highlightedText(screen), screenText(screen))
	}
	keyboard(w, tcell.KeyDown)
	w.paint(screen)
	if highlightedText(screen) != "North Star" {
		t.Fatal("did not cycle")
	}
	keyboard(w, tcell.KeyUp)
	w.paint(screen)
	if highlightedText(screen) != "north star" {
		t.Fatal("did not reverse")
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "not found")
	w.paint(screen)
	if !strings.Contains(screenText(screen), "No matches") {
		t.Fatal("no empty state", screenText(screen))
	}
	keyboard(w, tcell.KeyEscape)
	w.paint(screen)
	if w.draft.text() != "do not send" || w.busy != "" || screenText(screen) != initial || highlightedText(screen) != "" {
		t.Fatal("did not restore view", screenText(screen))
	}
}

func TestTranscriptFindSideIsolationAndStreaming(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "agent", Agent: "codex"}
	side := w.parallel.session("codex")
	side.draft.set("unsent")
	w.history = []turn{{who: "Codex", body: "Target"}}
	side.history = []turn{{who: "You", body: "hi"}, {who: "Codex", body: "Target target"}}
	side.request.text = "new question"
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	side.cancel = cancel
	screen := composerScreen(t, 72, 19)
	w.paint(screen)
	keyboard(w, tcell.KeyCtrlS)
	w.pasting = true
	typeText(w, "target")
	w.pasting = false
	w.paint(screen)
	if highlightedText(screen) != "Target" || !strings.Contains(screenText(screen), "1/2") {
		t.Fatal("crossed panes or pasted to draft", screenText(screen))
	}
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	if highlightedText(screen) != "target" {
		t.Fatal("same-line hits did not advance")
	}
	side.live.WriteString("TARGET")
	screen.SetSize(40, 14)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "2/3") {
		t.Fatal("stream moved selection", screenText(screen))
	}
	keyboard(w, tcell.KeyDown)
	w.paint(screen)
	if highlightedText(screen) != "TARGET" {
		t.Fatal("live match inaccessible")
	}
	keyboard(w, tcell.KeyEscape)
	w.paint(screen)
	if side.draft.text() != "unsent" || ctx.Err() != nil {
		t.Fatal("Esc stopped request or lost draft")
	}
}

func TestJumpByExchangeKeepsDraft(t *testing.T) {
	for _, side := range []bool{false, true} {
		t.Run(fmt.Sprintf("side=%t", side), func(t *testing.T) {
			w := fixture(t)
			w.layout = node{Pane: "chat"}
			draft, history := &w.draft, &w.history
			if side {
				w.layout = node{Pane: "agent", Agent: "codex"}
				s := w.parallel.session("codex")
				draft, history = &s.draft, &s.history
			}
			for i := 1; i <= 3; i++ {
				*history = append(*history, turn{who: "You", body: fmt.Sprintf("prompt %d", i)}, turn{who: "Codex", body: strings.Repeat("text\n", 22) + "end"})
			}
			draft.set("keep this")
			s := composerScreen(t, 80, 16)
			w.paint(s)
			jump := func(key tcell.Key, want string) {
				t.Helper()
				w.key(tcell.NewEventKey(key, 0, tcell.ModAlt))
				w.paint(s)
				if !strings.Contains(screenText(s), want) || draft.text() != "keep this" || draft.pos != len("keep this") {
					t.Fatal("lost position or draft", want, screenText(s))
				}
			}
			jump(tcell.KeyUp, "prompt 3")
			jump(tcell.KeyUp, "prompt 2")
			jump(tcell.KeyDown, "prompt 3")
			jump(tcell.KeyDown, "end")
			keyboard(w, tcell.KeyCtrlP)
			typeText(w, "previous exchange")
			keyboard(w, tcell.KeyEnter)
			w.paint(s)
			if !strings.Contains(screenText(s), "prompt 3") || w.menu != "" {
				t.Fatal("palette fallback", screenText(s))
			}
		})
	}
}

func TestTranscriptFindTabKeepsDraftAndRestoresFinder(t *testing.T) {
	w := fixture(t)
	w.layout = node{Split: "row", Ratio: 50, A: &node{Pane: "chat"}, B: &node{Pane: "agent", Agent: "codex"}}
	w.history = []turn{{who: "You", body: "Café"}}
	s := composerScreen(t, 120, 20)
	typeText(w, "/che")
	w.paint(s)
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "CAFÉ")
	w.paint(s)
	keyboard(w, tcell.KeyTab)
	if w.active().Pane != "agent" || w.draft.text() != "/che" {
		t.Fatal("Tab edited the hidden draft", w.draft.text(), w.active().Pane)
	}
	keyboard(w, tcell.KeyBacktab)
	w.paint(s)
	if highlightedText(s) != "Café" {
		t.Fatal("query lost", screenText(s))
	}
}

func TestJumpByExchangeInShortViewport(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "chat"}
	w.history = []turn{{who: "You", body: "first"}, {who: "Codex", body: "yes"}, {who: "You", body: "second"}}
	s := composerScreen(t, 72, 24)
	w.paint(s)
	jump := func(k tcell.Key) int {
		t.Helper()
		w.key(tcell.NewEventKey(k, 0, tcell.ModAlt))
		w.paint(s)
		w.paint(s)
		if highlightedText(s) != "You" {
			t.Fatal("missing prompt marker", screenText(s))
		}
		cells, cols, _ := s.GetContents()
		for i, c := range cells {
			_, _, flags := c.Style.Decompose()
			if flags&tcell.AttrReverse != 0 {
				return i / cols
			}
		}
		return -1
	}
	last := jump(tcell.KeyUp)
	if first := jump(tcell.KeyUp); first >= last || jump(tcell.KeyDown) != last {
		t.Fatal("marker did not move between visible prompts")
	}
	w.key(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModCtrl))
	w.paint(s)
	if highlightedText(s) != "" {
		t.Fatal("marker leaked after following tail")
	}
}

func TestJumpByExchangeBeforeStreaming(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "agent", Agent: "codex"}
	side := w.parallel.session("codex")
	side.cancel = func() {}
	side.request.text = "keep this question visible"
	screen := composerScreen(t, 72, 16)
	w.paint(screen)
	w.key(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModAlt))
	w.paint(screen)
	side.live.WriteString(strings.Repeat("line\n", 50) + "at tail")
	w.paint(screen)
	if !strings.Contains(screenText(screen), side.request.text) {
		t.Fatal("stream hid selected question", screenText(screen))
	}
	keyboard(w, tcell.KeyCtrlS)
	typeText(w, "at tail")
	w.paint(screen)
	if highlightedText(screen) != "at tail" {
		t.Fatal("live search missed tail")
	}
	side.live.WriteString(strings.Repeat("\nline", 25))
	w.paint(screen)
	keyboard(w, tcell.KeyEscape)
	w.paint(screen)
	if !strings.Contains(screenText(screen), side.request.text) || !strings.Contains(screenText(screen), "New output below") {
		t.Fatal("lost position while searching", screenText(screen))
	}
}

func TestJumpByExchangeHandlesEmptyTranscript(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "chat"}
	s := composerScreen(t, 72, 16)
	w.key(tcell.NewEventKey(tcell.KeyUp, 0, tcell.ModAlt))
	w.paint(s)
	w.history = []turn{{who: "You", body: "new message"}, {who: "Codex", body: strings.Repeat("line\n", 25) + "tail"}}
	w.paint(s)
	if !strings.Contains(screenText(s), "tail") {
		t.Fatal("jump from empty conversation moved new messages", screenText(s))
	}
}

func TestTranscriptFindAndJumpSlashCommands(t *testing.T) {
	for _, side := range []bool{false, true} {
		t.Run(fmt.Sprintf("side=%t", side), func(t *testing.T) {
			w := fixture(t)
			w.layout = node{Pane: "chat"}
			draft, history := &w.draft, &w.history
			if side {
				w.layout = node{Pane: "agent", Agent: "codex"}
				s := w.parallel.session("codex")
				draft, history = &s.draft, &s.history
			}
			screen := composerScreen(t, 80, 18)
			run := func(text string) {
				draft.set(text)
				keyboard(w, tcell.KeyEnter)
				w.paint(screen)
			}
			run("/find a phrase")
			if !strings.Contains(w.notice, "No messages yet") || w.active().local().finder != nil {
				t.Errorf("empty chat search %q", w.notice)
				keyboard(w, tcell.KeyEscape)
			}
			*history = []turn{{who: "You", body: "my question"}, {who: "Codex", body: "a phrase\n" + strings.Repeat("filler\n", 36) + "ending"}}
			run("/find A PHRASE")
			if highlightedText(screen) != "a phrase" || draft.text() != "" {
				t.Fatal("slash find did not open", screenText(screen))
			}
			keyboard(w, tcell.KeyEscape)
			run("/prev")
			if !strings.Contains(screenText(screen), "my question") || draft.text() != "" {
				t.Fatal("slash prev missed prompt", screenText(screen))
			}
			run("/next")
			if !strings.Contains(screenText(screen), "ending") || draft.text() != "" {
				t.Fatal("slash next missed tail", screenText(screen))
			}
			for _, text := range []string{"/prev 3", "/next invalid"} {
				run(text)
				if draft.text() != text || !strings.Contains(w.notice, "takes no arguments") || !strings.Contains(screenText(screen), "ending") {
					t.Fatalf("invalid jump changed draft or scroll, got draft %q notice %q", draft.text(), w.notice)
				}
			}
			if w.busy != "" || w.parallel.busy() || len(*history) != 2 {
				t.Fatal("navigation sent request")
			}
		})
	}
}
