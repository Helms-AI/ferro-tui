package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPromptPagingAfterResize(t *testing.T) {
	m, err := mod.Dashboard("Overview", []mod.Component{{Kind: "navigate", Value: "workflow:brief"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "overview", "Overview"
	w, _ := revisionFixture(t, m)
	if !w.modChat("/mod edit Overview") || w.menu != builderMenu {
		t.Fatal(w.notice)
	}
	const instruction = "Change the title to Delivery"
	typeText(w, instruction)
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	screen := composerScreen(t, 40, 14)
	for _, size := range []struct{ cols, rows int }{{40, 14}, {64, 30}, {44, 16}} {
		screen.SetSize(size.cols, size.rows)
		paint := func() []string {
			t.Helper()
			w.paint(screen)
			text := screenText(screen)
			if b.stage != builderReview || b.replies != nil || w.busy != "" || !strings.Contains(text, "1 linked Mod ID") || !strings.Contains(text, "Enter Send") || !strings.Contains(text, "Esc Edit") {
				t.Fatal("expected pending review with disclosure and controls", text)
			}
			return strings.Split(text, "\n")[4 : size.rows-1]
		}
		before := paint()
		step := max(1, len(before)-1)
		edge := func(row string) string { return strings.TrimRight(row, " ┃") }
		keyboard(w, tcell.KeyPgDn)
		after := paint()
		if w.scroll != step || edge(after[0]) != edge(before[len(before)-1]) {
			t.Errorf("%dx%d PgDn at %d, expected one overlapping line at %d", size.cols, size.rows, w.scroll, step)
		}
		// Position independently so equal fixed jumps cannot mask a PgUp failure.
		for range w.scroll {
			keyboard(w, tcell.KeyUp)
		}
		for range step + 1 {
			keyboard(w, tcell.KeyDown)
		}
		paint()
		keyboard(w, tcell.KeyPgUp)
		back := paint()
		if w.scroll != 1 || edge(back[0]) != edge(before[1]) {
			t.Errorf("%dx%d PgUp at %d, expected line 1", size.cols, size.rows, w.scroll)
		}
		for range w.scroll {
			keyboard(w, tcell.KeyUp)
		}
		paint()
	}
	keyboard(w, tcell.KeyEscape)
	if b.stage != builderChat || b.replies != nil || b.instruction.text() != instruction || w.menu != builderMenu || w.busy != "" || b.history.Revision() != 1 {
		t.Fatal("cancel must preserve the draft and leave review without dispatch")
	}
}
