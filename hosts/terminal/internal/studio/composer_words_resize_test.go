package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestComposerMissionWordsResize(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	const request = "Plan a mission: Ship offline search for 東京"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Ask agents" {
		t.Fatal("missing mission editor", w.notice)
	}
	original := w.query.text()
	check := func(cols, rows int, want string) {
		t.Helper()
		p.screen.SetSize(cols, rows)
		p.paint(p.screen)
		if w.query.text() != want || w.draft.text() != request || w.confirm != nil || w.parallel.busy() {
			t.Fatal("resize changed mission text or sent the question")
		}
		if rows < 30 {
			return
		}
		shown := screenText(p.screen)
		for _, word := range []string{"tasks", "verification"} {
			if count := strings.Count(want, word); count == 0 || strings.Count(shown, word) != count {
				t.Errorf("mission wraps inside %q at %dx%d", word, cols, rows)
			}
		}
	}
	check(100, 30, original)
	check(40, 14, original)
	const suffix = " and Zürich"
	typeText(w, suffix)
	check(100, 30, original+suffix)
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != request || w.menu != "" {
		t.Fatal("cancel lost original request")
	}
}
