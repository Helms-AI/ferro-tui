package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

func paintTools(t *testing.T, s toolsSnapshot, r rect, focus bool) string {
	t.Helper()
	cols, rows := r.x+r.w+1, r.y+r.h+1
	screen := composerScreen(t, cols, rows)
	s.draw(painter{screen, defaults().palette(), cols, rows}, r, focus)
	screen.Show()
	return screenText(screen)
}

func TestBuiltinToolsSnapshot(t *testing.T) {
	w := workspace{commands: []runner.Command{
		{ID: "a", Label: "Inspect", Risk: "private", Program: "/tools/inspect", Detail: "Inspect packages"},
		{ID: "b", Label: "Measure", Risk: "private", Program: "measure", Detail: "Measure time"},
	}, ready: map[string]bool{"a": true}}
	s := w.toolsSnapshot()
	w.tool = 1
	w.commands[0].Label = "Changed"
	w.ready["a"] = false
	r := rect{2, 1, 52, 9}
	got := paintTools(t, s, r, true)
	for _, text := range []string{"▌", "Inspect", "Private", "Missing", "inspect", "Inspect packages"} {
		if !strings.Contains(got, text) {
			t.Fatalf("missing %q in %s", text, got)
		}
	}
	if strings.Contains(got, "/tools") || strings.Contains(got, "Changed") {
		t.Fatal(got)
	}
	if _, ok := s.hit(r, 2); ok {
		t.Fatal("blank row selected")
	}
	got = paintTools(t, w.toolsSnapshot(), r, false)
	if !strings.Contains(got, "Unavailable · Run ferro-tui setup") || strings.Contains(got, "Measure time") || strings.Contains(got, "▌") {
		t.Fatal(got)
	}
}

func TestBuiltinToolsHitMatchesWrappedFooter(t *testing.T) {
	w := workspace{tool: 5}
	for _, label := range []string{"One", "Two", "Three", "Four", "Five", "Six", "Seven"} {
		w.commands = append(w.commands, runner.Command{Label: label, Program: "ferro"})
	}
	s := w.toolsSnapshot()
	for _, size := range []struct{ cols, rows, visible int }{{52, 8, 5}, {16, 8, 3}, {16, 2, 2}} {
		r := rect{3, 2, size.cols, size.rows}
		lines := strings.Split(paintTools(t, s, r, true), "\n")
		for row := -1; row <= r.h; row++ {
			index, ok := s.hit(r, row)
			if ok != (row >= 0 && row < size.visible) || (ok && !strings.Contains(lines[row+r.y], w.commands[index].Label)) {
				t.Fatalf("size %+v row %d maps to %d (%v)\n%s", size, row, index, ok, strings.Join(lines, "\n"))
			}
		}
	}
}

func TestBuiltinToolsEmpty(t *testing.T) {
	r := rect{0, 0, 30, 6}
	s := (&workspace{}).toolsSnapshot()
	if _, ok := s.hit(r, 0); ok || !strings.Contains(paintTools(t, s, r, true), "No tools") {
		t.Fatal("expected a non-interactive empty state")
	}
}
