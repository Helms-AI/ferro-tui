package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestQuestionSpaceResize(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.open("Chat")
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Ask selected agents")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Ask agents" {
		t.Fatal("missing question editor", w.menu)
	}
	lines := []string{"Plan search", "Read index", "Check cache", "Model sync", "Audit file", "Test merge", "Review UI", "Ship plan"}
	for i, line := range lines {
		if i > 0 {
			keyboard(w, tcell.KeyCtrlN)
		}
		typeText(w, line)
	}
	check := func(cols, rows int, all bool) {
		t.Helper()
		p.screen.SetSize(cols, rows)
		p.paint(p.screen)
		shown := screenText(p.screen)
		if all {
			for _, line := range lines {
				if !strings.Contains(shown, line) {
					t.Errorf("tall question editor hid %q", line)
				}
			}
		}
		x, y, visible := p.screen.GetCursor()
		screenRows := strings.Split(shown, "\n")
		last := lines[len(lines)-1]
		if !visible || y < 0 || y >= len(screenRows) || !strings.Contains(screenRows[y], last) || x != width(strings.SplitN(screenRows[y], last, 2)[0]+last) {
			t.Fatalf("caret not after last line at %dx%d: %d,%d visible=%v\n%s", cols, rows, x, y, visible, shown)
		}
		if w.query.text() != strings.Join(lines, "\n") || w.choice != 0 || w.confirm != nil || w.parallel.busy() {
			t.Fatal("resize changed question or started work")
		}
	}
	check(120, 42, true)
	check(40, 14, false)
	if text := screenText(p.screen); !strings.Contains(text, "[x] Codex") || !strings.Contains(text, "[x] Claude Code") {
		t.Fatal("recipients hidden", text)
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, " ")
	keyboard(w, tcell.KeyBacktab)
	check(120, 42, true)
	if text := screenText(p.screen); !strings.Contains(text, "[ ] Codex") || !strings.Contains(text, "[x] Claude Code") || w.parallel.form.selected["codex"] || !w.parallel.form.selected["claude"] {
		t.Fatal("lost recipient selection after resizing", text)
	}
}
