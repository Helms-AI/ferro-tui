package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDrawLayoutMap(t *testing.T) {
	s := composerScreen(t, 148, 30)
	p := painter{s, defaults().palette(), 148, 30}
	area := rect{4, 3, 140, 24}
	n := node{Split: "row", Ratio: 45, A: &node{Pane: "chat"}, B: &node{Split: "column", Ratio: 40, A: &node{Pane: "agent", Agent: "claude"}, B: &node{Pane: "mod", Mod: "pulse", state: &paneState{text: "private"}}}}
	drawLayoutMap(p, area, n, 1)
	s.Show()
	if strings.Contains(screenText(s), "private") || n.A.state != nil || n.B.A.state != nil || n.B.B.state.text != "private" {
		t.Fatal("map read or changed live state")
	}
	for _, cell := range []struct {
		x, y int
		want rune
	}{{67, 3, '│'}, {67, 26, '│'}, {68, 12, '─'}, {143, 12, '─'}} {
		r, _, _, _ := s.GetContent(cell.x, cell.y)
		if r != cell.want {
			t.Errorf("divider at %d,%d = %q", cell.x, cell.y, r)
		}
	}
	for i, tile := range n.tiles(area, 1) {
		label := []string{"1 · Chat", "2 · Claude Code", "3 · Mod pulse"}[i]
		x, y := tile.x+(tile.w-width(label))/2, tile.y+tile.h/2
		for j, ch := range []rune(label) {
			r, _, style, _ := s.GetContent(x+j, y)
			_, _, attrs := style.Decompose()
			if r != ch || (attrs&tcell.AttrBold != 0) != (i == 1) {
				t.Fatalf("wrong centered label or highlight on %q, got %q", label, r)
			}
		}
	}
}

func TestDrawLayoutMapNarrow(t *testing.T) {
	s := composerScreen(t, 48, 24)
	p := painter{s, defaults().palette(), 48, 24}
	n := node{Split: "row", Ratio: 50, A: &node{Pane: "tools"}, B: &node{Pane: "panel", Title: "private", Items: []item{{Label: "private", Value: "private"}}}}
	area := rect{4, 2, 40, 8}
	for i, label := range []string{"1 · Tools", "2 · Dashboard"} {
		drawLayoutMap(p, area, n, i)
		s.Show()
		got := strings.TrimSpace(screenText(s))
		if got != label {
			t.Fatalf("focus %d: %q", i, got)
		}
	}
}

func TestDrawLayoutMapBounds(t *testing.T) {
	s := composerScreen(t, 48, 28)
	p := painter{s, defaults().palette(), 48, 28}
	n := node{Split: "column", Ratio: 40, A: &node{Pane: "agent", Agent: "codex"}, B: &node{Pane: "mod", Mod: "long-reference-with-a-distinct-suffix"}}
	for _, area := range []rect{{3, 2, 1, 24}, {3, 2, 2, 24}, {3, 2, 20, 22}, {3, 2, 0, 22}, {3, 2, 30, 0}} {
		s.Fill('#', tcell.StyleDefault)
		drawLayoutMap(p, area, n, 1)
		s.Show()
		for y := 0; y < p.h; y++ {
			for x := 0; x < p.w; x++ {
				if x >= area.x && x < area.x+area.w && y >= area.y && y < area.y+area.h {
					continue
				}
				if r, _, _, _ := s.GetContent(x, y); r != '#' {
					t.Fatalf("painted outside %+v at %d,%d", area, x, y)
				}
			}
		}
		if area.w == 20 && !strings.Contains(screenText(s), "suffix") {
			t.Fatal("lost distinguishing suffix")
		}
	}
}
