package studio

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestDockHeaderEdges(t *testing.T) {
	for _, tc := range []struct {
		direction string
		x, y      int
		split     string
		first     bool
	}{
		{"left", 34, 12, "row", true},
		{"right", 138, 12, "row", false},
		{"above", 85, 3, "column", true},
		{"below", 85, 21, "column", false},
	} {
		t.Run(tc.direction, func(t *testing.T) {
			p := newPointerTest(t, "Project")
			before := p.layout.clone()
			p.at(4, 2, tcell.Button1)
			p.at(tc.x, tc.y, tcell.Button1)
			text := strings.ToLower(screenText(p.screen))
			if !strings.Contains(text, tc.direction) || !strings.Contains(text, "esc cancel") {
				t.Errorf("missing active drop target for %s", tc.direction)
			}
			if !reflect.DeepEqual(before, p.layout) {
				t.Fatal("tree mutated while previewing")
			}
			if _, err := os.Stat(filepath.Join(p.config, "settings.json")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("saved before drop")
			}
			p.at(tc.x, tc.y, tcell.ButtonNone)
			n := p.layout
			if n.Split != "column" || n.B.Pane != "chat" || n.A.Split != tc.split || n.A.Ratio != 50 || n.Ratio != 60 {
				t.Fatalf("wrong dock tree %+v", n)
			}
			if (n.A.A.Pane == "files") != tc.first || p.active().Pane != "files" || len(n.leaves()) != 3 {
				t.Fatal("lost pane, placement or focus")
			}
			saved := p.saved(t, "Project")
			if saved.A.Split != tc.split || saved.B.Pane != "chat" {
				t.Fatal("dock did not persist")
			}
		})
	}
}

func TestDockSwapPreservesLayoutAndPanel(t *testing.T) {
	p := newPointerTest(t, "Project")
	*p.layout.B.B = node{Pane: "panel", Title: "Checks", Items: []item{{Label: "Compile", Action: "check"}}}
	p.paint(p.screen)
	p.at(50, 24, tcell.Button1)
	p.at(16, 15, tcell.ButtonNone)
	if p.focus != 0 || p.active().Title != "Checks" || len(p.active().Items) != 1 || p.active().Items[0].Action != "check" ||
		p.layout.B.B.Pane != "files" || p.layout.Ratio != 23 || p.layout.B.Ratio != 60 {
		t.Fatalf("center must swap complete nodes %+v", p.layout)
	}
}

func TestDockCancelAndNoClickThrough(t *testing.T) {
	for _, tc := range []string{"escape", "outside", "self", "resize", "divider", "menu"} {
		t.Run(tc, func(t *testing.T) {
			p := newPointerTest(t, "Project")
			p.at(80, 2, tcell.Button1)
			p.at(5, 10, tcell.Button1)
			x, y := 5, 10
			switch tc {
			case "escape":
				keyboard(p.workspace, tcell.KeyEscape)
			case "outside":
				x, y = 52, 0
			case "self":
				x, y = 40, 8
			case "resize":
				p.screen.SetSize(120, 30)
				p.paint(p.screen)
			case "divider":
				x, y = 32, 9
			case "menu":
				keyboard(p.workspace, tcell.KeyF1)
			}
			p.at(x, y, tcell.ButtonNone)
			if p.focus != 0 || p.name != "Project" || p.layout.A.Pane != "files" || p.layout.B.A.Pane != "source" || p.confirm != nil {
				t.Fatal("cancel changed workspace")
			}
			if _, err := os.Stat(filepath.Join(p.config, "settings.json")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("saved canceled operation")
			}
		})
	}
}
func TestDockSingleClickAndCollapsedView(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.at(80, 2, tcell.Button1)
	p.at(80, 2, tcell.ButtonNone)
	if p.active().Pane != "source" {
		t.Fatal("header click lost focus")
	}
	p.zoom = true
	p.paint(p.screen)
	p.at(80, 2, tcell.Button1)
	p.at(10, 12, tcell.Button1)
	p.at(10, 12, tcell.ButtonNone)
	if !p.zoom || p.active().Pane != "source" || p.layout.A.Pane != "files" {
		t.Fatal("zoom accidentally docked")
	}
}

func TestDockWithKeyboard(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.menuAt("Commands")
	p.paint(p.screen)
	p.dockFocused("right")
	p.paint(p.screen)
	if p.menu != "" || !strings.Contains(p.footer(140), "Target") {
		t.Fatal("target selection not active")
	}
	keyboard(p.workspace, tcell.KeyTab)
	keyboard(p.workspace, tcell.KeyEnter)
	if p.layout.Split != "column" || p.layout.A.Pane != "source" || p.layout.B.A.Pane != "chat" || p.layout.B.B.Pane != "files" || p.focus != 2 {
		t.Fatal("keyboard target changed or not docked")
	}
	p.paint(p.screen)
	p.dockFocused("swap")
	keyboard(p.workspace, tcell.KeyEscape)
	if p.focus != 2 || p.layout.B.B.Pane != "files" {
		t.Fatal("escape changed dock")
	}
}

func TestDockInsufficientRoomAndUnsaved(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.screen.SetSize(100, 40)
	p.paint(p.screen)
	p.at(55, 2, tcell.Button1)
	p.at(25, 30, tcell.ButtonNone)
	if p.layout.B.A.Pane != "source" || !strings.Contains(p.notice, "room") {
		t.Fatal("dock hid the target", p.notice)
	}
	p.screen.SetSize(160, 40)
	p.name = ""
	p.notice = ""
	p.paint(p.screen)
	p.at(4, 2, tcell.Button1)
	p.at(95, 10, tcell.ButtonNone)
	if p.layout.A.Pane != "source" || p.name != "" || !strings.Contains(p.notice, "Unsaved") {
		t.Fatal("unsaved move lost")
	}
	if _, err := os.Stat(filepath.Join(p.config, "settings.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("persisted an unsaved view")
	}
}

func TestDockPreservesPinnedSource(t *testing.T) {
	p := sourcePair(t)
	s := p.active().local()
	s.pinned = "alpha.ferro"
	s.find("row 042")
	p.paint(p.screen)
	p.at(80, 2, tcell.Button1)
	p.at(17, 18, tcell.ButtonNone)
	state := p.active().local()
	if p.focus != 0 || p.active().Pane != "source" || state.pinned != "alpha.ferro" || state.query != "row 042" || state.line != 42 {
		t.Fatal("source state did not follow the pane")
	}
	saved, err := os.ReadFile(filepath.Join(p.config, "settings.json"))
	if err != nil || strings.Contains(string(saved), "alpha.ferro") || strings.Contains(string(saved), "row 042") {
		t.Fatal("leaked runtime state", err)
	}
}

func TestDockRejectsExcessDepth(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.layout = node{Split: "row", Ratio: 40, A: &node{Pane: "files"}, B: &node{Pane: "status"}}
	anchor := p.layout.B
	for range 5 {
		anchor.divide("column", "status")
		anchor = anchor.A
	}
	// Move one of the other leaves to a target that's already six splits deep.
	p.layout.A.divide("column", "tools")
	p.screen.SetSize(170, 80)
	p.paint(p.screen)
	original := p.layout.clone()
	if err := original.validate(0); err != nil {
		t.Fatal(err)
	}
	p.at(4, 2, tcell.Button1)
	p.at(71, 6, tcell.Button1)
	if !strings.Contains(screenText(p.screen), "Layout limit reached") {
		t.Fatal("no depth feedback")
	}
	p.at(71, 6, tcell.ButtonNone)
	if !reflect.DeepEqual(p.layout, original) || p.focus != 0 {
		t.Fatal("invalid layout committed")
	}
}

func TestDockKeyboardBlockedState(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.screen.SetSize(100, 40)
	p.layout = node{Split: "column", Ratio: 45, A: &node{Pane: "chat"}, B: &node{Split: "row", Ratio: 25, A: &node{Pane: "files"}, B: &node{Pane: "source"}}}
	p.focus = 2
	p.paint(p.screen)
	p.dockFocused("right")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Need more room") || strings.Contains(p.footer(100), "Enter Place") {
		t.Fatal("blocked destination should explain why and hide apply")
	}
	keyboard(p.workspace, tcell.KeyBacktab)
	p.paint(p.screen)
	if !strings.Contains(p.footer(100), "Enter Place") {
		t.Fatal("expected a reachable destination")
	}
}

func TestDockCommandPalette(t *testing.T) {
	p := newPointerTest(t, "Project")
	keyboard(p.workspace, tcell.KeyCtrlP)
	typeText(p.workspace, "dock below")
	p.paint(p.screen)
	keyboard(p.workspace, tcell.KeyEnter)
	p.paint(p.screen)
	text := screenText(p.screen)
	if !strings.Contains(text, "↓ Dock below") || !strings.Contains(text, "Esc Cancel") {
		t.Fatal("command did not enter docking mode")
	}
	keyboard(p.workspace, tcell.KeyEnter)
	p.paint(p.screen)
	if p.layout.A.Split != "column" || p.layout.A.B.Pane != "files" || p.focus != 1 {
		t.Fatal("wrong command palette move")
	}
}

func TestDockCompactFeedback(t *testing.T) {
	p := newPointerTest(t, "Project")
	p.screen.SetSize(40, 40)
	p.focus = 1
	p.paint(p.screen)
	p.at(4, 2, tcell.Button1)
	p.at(1, 26, tcell.Button1)
	if strings.Count(screenText(p.screen), "Need more room") != 1 || width(p.footer(40)) > 38 {
		t.Fatal("invalid compact docking feedback")
	}
}
