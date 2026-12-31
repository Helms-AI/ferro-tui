package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func composerScreen(t *testing.T, cols, rows int) tcell.SimulationScreen {
	t.Helper()
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(screen.Fini)
	screen.SetSize(cols, rows)
	return screen
}

func TestComposerNewlinesAndSend(t *testing.T) {
	w := fixture(t)
	typeText(w, "one")
	w.key(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModAlt))
	typeText(w, "two")
	keyboard(w, tcell.KeyCtrlN)
	typeText(w, "three")
	if got := w.draft.text(); got != "one\ntwo\nthree" || w.notice != "" {
		t.Fatalf("draft %q, notice %q", got, w.notice)
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "/help")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Shortcuts" || w.draft.text() != "" {
		t.Fatal("plain Enter must still submit")
	}
}

func TestComposerPasteScrollAndCursor(t *testing.T) {
	w := fixture(t)
	screen := composerScreen(t, 40, 14)
	w.pasting = true
	for _, word := range []string{"first", "second", "third", "fourth", "fifth"} {
		typeText(w, word)
		keyboard(w, tcell.KeyEnter)
	}
	typeText(w, "last")
	w.pasting = false
	w.paint(screen)
	if w.draft.text() != "first\nsecond\nthird\nfourth\nfifth\nlast" || w.menu != "" || len(w.history) != 0 {
		t.Fatal("paste changed draft or submitted")
	}
	rows := strings.Split(screenText(screen), "\n")
	x, y, visible := screen.GetCursor()
	if !visible || !strings.Contains(rows[y], "last") || x != 14 || !strings.Contains(rows[y-3], "Message third") || strings.Contains(screenText(screen), "second") {
		t.Fatalf("expected four rows and caret after last, got %d,%d %t\n%s", x, y, visible, screenText(screen))
	}
	for range 5 {
		keyboard(w, tcell.KeyUp)
	}
	w.paint(screen)
	if got := w.draft.pos; got != 4 || !strings.Contains(screenText(screen), "Message first") || strings.Contains(screenText(screen), "fifth") {
		t.Fatalf("scroll to first row, pos=%d\n%s", got, screenText(screen))
	}
}

func TestComposerNavigationUsesCellColumns(t *testing.T) {
	w := fixture(t)
	screen := composerScreen(t, 40, 14)
	w.draft.set("abcde\nx\n界👩‍🔬")
	w.paint(screen)
	keyboard(w, tcell.KeyUp)
	if got := string(w.draft.runes[:w.draft.pos]); got != "abcde\nx" {
		t.Fatalf("short row caret at %q", got)
	}
	keyboard(w, tcell.KeyUp)
	if w.draft.pos != 4 {
		t.Fatalf("lost preferred visual column, got %d", w.draft.pos)
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyDown)
	if w.draft.pos != len(w.draft.runes) {
		t.Fatal("caret inside an emoji")
	}
}

func TestComposerWrapAndResize(t *testing.T) {
	w := fixture(t)
	screen := composerScreen(t, 40, 14)
	w.draft.set(strings.Repeat("a", 26) + "界z")
	w.paint(screen)
	x, y, visible := screen.GetCursor()
	rows := strings.Split(screenText(screen), "\n")
	if !visible || !strings.Contains(rows[y], "界") || !strings.Contains(rows[y-1], "Message") || x != 13 {
		t.Fatalf("wide character must wrap whole, caret %d,%d\n%s", x, y, screenText(screen))
	}
	keyboard(w, tcell.KeyUp)
	if w.draft.pos != 3 {
		t.Errorf("expected third cell on first line, got %d", w.draft.pos)
	}
	screen.SetSize(70, 16)
	w.paint(screen)
	x, y, visible = screen.GetCursor()
	if !visible || !strings.Contains(strings.Split(screenText(screen), "\n")[y], "Message") || x != 13 {
		t.Fatal("caret misplaced after resize", x, y, screenText(screen))
	}
}

func TestComposerDeletesWholeGraphemes(t *testing.T) {
	w := fixture(t)
	for _, cluster := range []string{"e\u0301", "👨‍👩‍👧‍👦", "👍🏽", "🇩🇪"} {
		w.draft.set("A" + cluster + "B")
		keyboard(w, tcell.KeyLeft)
		keyboard(w, tcell.KeyBackspace2)
		if got := w.draft.text(); got != "AB" || w.draft.pos != 1 {
			t.Errorf("backspace split %q, got %q", cluster, got)
		}
		w.draft.set("A" + cluster + "B")
		keyboard(w, tcell.KeyLeft)
		keyboard(w, tcell.KeyLeft)
		if w.draft.pos != 1 {
			t.Errorf("arrow split %q", cluster)
		}
		keyboard(w, tcell.KeyDelete)
		if got := w.draft.text(); got != "AB" {
			t.Errorf("delete split %q, got %q", cluster, got)
		}
		w.draft.set(cluster + "B")
		keyboard(w, tcell.KeyHome)
		keyboard(w, tcell.KeyRight)
		if w.draft.pos != len([]rune(cluster)) {
			t.Errorf("right arrow split %q", cluster)
		}
	}
}

func TestComposerPasteLimit(t *testing.T) {
	w := fixture(t)
	w.pasting = true
	typeText(w, strings.Repeat("x", 16384))
	if w.notice != "" {
		t.Fatal("premature warning")
	}
	typeText(w, "overflow")
	w.pasting = false
	if !strings.Contains(w.notice, "Paste") || !strings.Contains(w.notice, "16,384") || len(w.draft.runes) != 16384 {
		t.Fatal("missing explicit paste warning", w.notice, len(w.draft.runes))
	}
}

func TestComposerCoexistsWithAttachment(t *testing.T) {
	w := fixture(t)
	screen := composerScreen(t, 122, 21)
	w.open("Project")
	w.show("chat")
	w.attachmentName = "main.ferro"
	w.draft.set("one\ntwo\nthree\nfour\nfive")
	w.history = []turn{{who: "You", body: strings.Repeat("earlier\n", 24)}}
	w.paint(screen)
	shown := screenText(screen)
	if !strings.Contains(shown, "+ main.ferro") || !strings.Contains(shown, "Message two") || !strings.Contains(shown, "five") {
		t.Fatal("attachment collided with composer", shown)
	}
	keyboard(w, tcell.KeyPgUp)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "earlier") {
		t.Fatal("history is inaccessible")
	}
}

func TestComposerLegacyTerminal(t *testing.T) {
	w := fixture(t)
	events := make(chan tcell.Event, 80)
	processor := tcell.NewInputProcessor(events)
	processor.ScanUTF8([]byte("left\x1b\rright\x0emore"))
	for len(events) > 0 {
		event := <-events
		if k, ok := event.(*tcell.EventKey); ok {
			w.key(k)
		}
	}
	if got := w.draft.text(); got != "left\nright\nmore" {
		t.Errorf("Alt+Enter / Ctrl+N produced %q", got)
	}
}

func TestComposerGraphemeJoinedAtCaret(t *testing.T) {
	w := fixture(t)
	w.draft.set("👩🔬")
	keyboard(w, tcell.KeyLeft)
	typeText(w, "\u200d")
	keyboard(w, tcell.KeyBackspace)
	if got := w.draft.text(); got != "" {
		t.Errorf("backspace only removed part of joined glyph, left %q", got)
	}
}
