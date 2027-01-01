package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatComposerWrapsWholeWordAndKeepsCaret(t *testing.T) {
	w := fixture(t)
	screen := composerScreen(t, 40, 14)
	const first = "Check the local changes"
	const word = "before"
	const draft = first + " " + word
	typeText(w, draft)
	w.paint(screen)
	x, y, visible := screen.GetCursor()
	rows := strings.Split(screenText(screen), "\n")
	if !visible || y < 1 {
		t.Fatal("expected visible caret on a continuation row")
	}
	if !strings.HasSuffix(strings.TrimSpace(rows[y-1]), first) || strings.TrimSpace(rows[y]) != word {
		t.Errorf("expected the entire word %q on the next line, got %q and %q", word, rows[y-1], rows[y])
	}
	start := strings.Index(rows[y-1], first)
	if start < 0 || x != start+len(word) || w.draft.text() != draft || w.draft.pos != len(draft) {
		t.Errorf("expected caret after the whole word, got x=%d pos=%d text=%q", x, w.draft.pos, w.draft.text())
	}
	keyboard(w, tcell.KeyUp)
	w.paint(screen)
	if col, row, shown := screen.GetCursor(); !shown || col != start+len(word) || row != y-1 || w.draft.pos != len(word) || w.draft.text() != draft {
		t.Errorf("Up lost visual column or changed the draft: cursor=(%d,%d) pos=%d", col, row, w.draft.pos)
	}
	keyboard(w, tcell.KeyDown)
	w.paint(screen)
	if col, row, shown := screen.GetCursor(); !shown || col != start+len(word) || row != y || w.draft.pos != len(draft) || w.draft.text() != draft {
		t.Errorf("Down failed to return to the original caret: cursor=(%d,%d) pos=%d", col, row, w.draft.pos)
	}
}
