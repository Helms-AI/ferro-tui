package studio

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Reference the original full-history algorithm, including the scrollbar
// drawn by lines when more rows exist above the visible tail.
func fullBuilderHistory(p painter, area rect, b *modBuilder) {
	var rows []line
	appendText := func(text, color string) {
		for _, part := range wrap(text, area.w-5) {
			rows = append(rows, line{part, color, false})
		}
	}
	for _, turn := range b.turns {
		appendText("You  "+turn.request, p.Text)
		appendText(turn.result, p.Good)
	}
	if b.issue != nil {
		appendText(b.issue.Error(), p.Warning)
	}
	p.lines(area, rows, 0, true)
}

func TestBuilderTailEquivalence(t *testing.T) {
	w := fixture(t)
	b := &w.mods.builder
	m, err := mod.Dashboard("Overview", []mod.Component{{Kind: "text", Value: "Ready"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.history.Push(m); err != nil {
		t.Fatal(err)
	}
	actual, expected := composerScreen(t, 40, 14), composerScreen(t, 40, 14)
	colors := defaults().palette()
	check := func(phase string, cols, height int) {
		t.Helper()
		actual.SetSize(cols, height)
		expected.SetSize(cols, height)
		actual.Clear()
		expected.Clear()

		w.drawBuilder(painter{actual, colors, cols, height})
		left, _ := b.columns(cols)
		area := rect{0, 2, left, height - 6}
		fullBuilderHistory(painter{expected, colors, cols, height}, area, b)
		for y := area.y; y < area.y+area.h; y++ {
			for x := 0; x < left; x++ {
				got, gmarks, gstyle, gw := actual.GetContent(x, y)
				want, wmarks, wstyle, ww := expected.GetContent(x, y)
				if got != want || !slices.Equal(gmarks, wmarks) || gstyle != wstyle || gw != ww {
					t.Fatalf("%s at %dx%d, cell (%d,%d): got %q %q width %d style %v, want %q %q width %d style %v", phase, cols, height, x, y, got, gmarks, gw, gstyle, want, wmarks, ww, wstyle)
				}
			}
		}
	}
	b.showRevision("Short", m)
	check("fits", 40, 14)
	check("exact fit", 40, 8)
	check("one extra line", 40, 7)
	for i := 1; i <= 21; i++ {
		b.showRevision(fmt.Sprintf("%02d 東京 e\u0301 💻\t\n\n%s", i, strings.Repeat("layout 👩‍💻 ", 6)), m)
		check("appended or rolled", 40, 14)
	}
	if len(b.turns) != 20 {
		t.Fatalf("rolling history retained %d turns", len(b.turns))
	}
	for _, size := range [][2]int{{40, 28}, {40, 8}, {40, 14}, {83, 14}, {84, 14}, {135, 26}, {135, 12}, {135, 26}} {
		check("resize", size[0], size[1])
	}
	last := &b.turns[len(b.turns)-1]
	last.request = strings.Replace(last.request, "21", "AB", 1)
	check("same length request", 135, 26)
	last.result = strings.Repeat("X", len(last.result))
	check("same length receipt", 135, 26)
	for _, kind := range []string{"metric", "button"} {
		_, err := mod.Dashboard("Invalid", []mod.Component{{Kind: kind}})
		if !errors.As(err, &b.issue) {
			t.Fatalf("expected diagnostic for %s", kind)
		}
		check(kind, 135, 26)
		check(kind, 40, 9)
		check(kind, 40, 16)
		check(kind, 135, 26)
	}
	b.issue = nil
	check("error cleared", 135, 26)
	colors.Text, colors.Good = colors.Good, colors.Text
	check("palette changed", 135, 26)
}
