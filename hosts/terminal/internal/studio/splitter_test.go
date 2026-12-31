package studio

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

type pointerTest struct {
	*workspace
	screen tcell.SimulationScreen
}

func newPointerTest(t *testing.T, view string) *pointerTest {
	t.Helper()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	s.SetSize(140, 40)
	w := fixture(t)
	w.open(view)
	w.paint(s)
	return &pointerTest{w, s}
}
func (p *pointerTest) at(x, y int, button tcell.ButtonMask) {
	p.mouse(p.screen, tcell.NewEventMouse(x, y, button, tcell.ModNone))
	p.paint(p.screen)
}
func (p *pointerTest) saved(t *testing.T, view string) node {
	t.Helper()
	cfg, err := loadSettings(p.config)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Layouts[view]
}
func TestDragColumnBoundary(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.at(32, 7, tcell.Button1)
	p.at(49, 9, tcell.Button1)
	if p.layout.Ratio != 35 || p.focus != 0 || !strings.Contains(screenText(p.screen), "Esc Cancel") {
		t.Errorf("no live resize or focus changed: %d%%, focus %d", p.layout.Ratio, p.focus)
	}
	if _, e := os.Stat(filepath.Join(p.config, "settings.json")); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("saved before release")
	}
	p.at(56, 8, tcell.ButtonNone)
	if p.layout.Ratio != 40 || p.saved(t, "Project").Ratio != 40 || p.focus != 0 {
		t.Fatal("release position not committed")
	}
}
func TestDragNestedBoundaryWithNotice(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.notice = strings.Repeat("detail ", 60)
	p.paint(p.screen)
	y := -1
	for i, row := range strings.Split(screenText(p.screen), "\n") {
		if strings.Contains(row, "──") {
			y = i
			break
		}
	}
	if y < 0 {
		t.Fatal("missing horizontal split")
	}
	p.at(75, y, tcell.Button1)
	p.at(12, 12, tcell.Button1)
	if p.layout.B.Ratio >= 40 || p.layout.Ratio != 23 {
		t.Fatal("wrong split moved", p.layout.B.Ratio)
	}
	p.at(12, 12, tcell.ButtonNone)
	if p.saved(t, "Project").B.Ratio != p.layout.B.Ratio {
		t.Fatal("nested change not saved")
	}
}
func TestDragCancelAndBounds(t *testing.T) {
	p := newPointerTest(t, "Tools")
	p.at(47, 10, tcell.Button1)
	p.at(139, 0, tcell.Button1)
	if p.layout.tiles(rect{0, 2, 140, 36}, 0)[0].w != 79 {
		t.Error("primary pane minimum not respected")
	}
	keyboard(p.workspace, tcell.KeyEscape)
	p.at(130, 1, tcell.Button1)
	p.at(130, 1, tcell.ButtonNone)
	if p.layout.Ratio != 34 || p.focus != 0 || p.menu != "" {
		t.Error("cancel did not restore original state")
	}
	p.at(47, 10, tcell.Button1)
	p.at(0, 0, tcell.ButtonNone)
	if p.layout.tiles(rect{0, 2, 140, 36}, 0)[0].w != 28 {
		t.Error("tool rail minimum not respected")
	}
}
func TestDragFromContentDoesNotClickOtherControls(t *testing.T) {
	p := newPointerTest(t, "Tools")
	p.at(4, 5, tcell.Button1)
	p.at(50, 0, tcell.Button1)
	p.at(50, 0, tcell.ButtonNone)
	if p.tool != 1 || p.menu != "" || p.name != "Tools" {
		t.Fatal("motion activated unrelated controls")
	}
}
func TestDoubleClickBalancesOnlyThatSplit(t *testing.T) {
	p := newPointerTest(t, "Project")
	for range 2 {
		p.at(75, 23, tcell.Button1)
		p.at(75, 23, tcell.ButtonNone)
	}
	if p.layout.B.Ratio != 50 || p.saved(t, "Project").B.Ratio != 50 || p.layout.Ratio != 23 {
		t.Fatal("did not balance nested split")
	}
}
func TestNoHiddenDragTargets(t *testing.T) {
	for _, size := range [][2]int{{70, 30}, {140, 40}} {
		p := newPointerTest(t, "Project")
		p.screen.SetSize(size[0], size[1])
		p.zoom = size[0] > 100
		p.paint(p.screen)
		p.at(32, 6, tcell.Button1)
		p.at(55, 9, tcell.Button1)
		p.at(55, 9, tcell.ButtonNone)
		if p.layout.Ratio != 23 {
			t.Fatal("dragged invisible boundary")
		}
	}
}
func TestSavedSplitIsolation(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.focus = 1
	p.resize(-5)
	p.saveAs("Writing")
	p.resize(-5)
	if p.saved(t, "Project").B.Ratio != 55 || p.saved(t, "Writing").B.Ratio != 50 {
		t.Fatal("editing copy overwrote original layout")
	}
}
func TestDragInterruptedByResize(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.at(32, 6, tcell.Button1)
	p.at(62, 6, tcell.Button1)
	p.screen.SetSize(70, 20)
	p.paint(p.screen)
	p.at(50, 5, tcell.ButtonNone)
	if p.layout.Ratio != 23 || p.saved(t, "Project").Ratio != 23 || p.focus != 0 {
		t.Fatal("terminal resize did not cancel drag")
	}
}

func TestCompactNavigationTargets(t *testing.T) {
	p := newPointerTest(t, "Chat")
	p.screen.SetSize(60, 20)
	p.paint(p.screen)
	p.at(43, 0, tcell.Button1)
	p.at(43, 0, tcell.ButtonNone)
	if p.menu != "" {
		t.Fatal("blank header opened", p.menu)
	}
	p.at(32, 0, tcell.Button1)
	if p.name != "Tools" {
		t.Fatal("visible Tools tab unavailable")
	}
}

func TestCompactResizeHint(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.screen.SetSize(40, 40)
	p.focus = 1
	p.paint(p.screen)
	p.at(15, 23, tcell.Button1)
	if !strings.Contains(screenText(p.screen), "Esc Cancel") || len(p.footer(40)) > 38 {
		t.Fatalf("resize hint doesn't fit at minimum width: %q", p.footer(40))
	}
}

func TestClampedDragPreservesRatio(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.screen.SetSize(90, 40)
	p.paint(p.screen)
	p.at(24, 7, tcell.Button1)
	p.at(0, 7, tcell.Button1)
	p.at(0, 7, tcell.ButtonNone)
	if p.layout.Ratio != 23 || p.saved(t, "Project").Ratio != 23 {
		t.Fatal("stationary split changed layout", p.layout.Ratio)
	}
}

func TestResizeProtectsUnsavedLayouts(t *testing.T) {
	for _, name := range []string{"Generated", "Preview"} {
		t.Run(name, func(t *testing.T) {
			p := newPointerTest(t, "Project")
			p.saveAs(name)
			if name == "Generated" {
				p.proposal = proposal{kind: "ferro-ui", body: `{"split":"row","ratio":50,"a":{"pane":"files"},"b":{"pane":"chat"}}`}
				p.accept()
				p.paint(p.screen)
				p.at(70, 7, tcell.Button1)
				p.at(55, 7, tcell.ButtonNone)
			} else {
				p.show("review")
				p.split("row")
				p.resize(-5)
			}
			if p.saved(t, name).Ratio != 23 {
				t.Fatal("unsaved layout overwrote", name)
			}
			p.saveAs("New")
			if p.saved(t, "New").Ratio == 23 || p.saved(t, "New").Ratio != p.layout.Ratio {
				t.Fatal("explicit save did not retain edits")
			}
		})
	}
}

func TestDragProtectsStackedPanes(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.focus = 1
	p.split("column")
	p.paint(p.screen)
	p.at(75, 23, tcell.Button1)
	p.at(75, 10, tcell.ButtonNone)
	if len(p.frame.panes) != 4 || p.frame.panes[1].h < 8 || p.frame.panes[2].h < 8 {
		t.Fatal("drag collapsed panes with room to fit", p.frame.panes)
	}
}
