package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPausedModInspect(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	p.screen.SetSize(40, 14)
	w.mods.entries = []mod.Entry{{Path: "/other", Problem: "Other failure"}, {Path: "/panel", Problem: "view[0].binding · Choose workspace.files, tools.ready, run.check, run.test, run.build"}}
	w.mods.path = "/panel"
	w.menuAt(modDetailMenu)
	manageOption(t, w, "View details")
	p.paint(p.screen)
	got := screenText(p.screen)
	if strings.Contains(got, "Other failure") || !strings.Contains(got, "view[0].binding") || !strings.Contains(got, "run.build") {
		t.Fatal(got)
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != modDetailMenu || w.mods.path != "/panel" {
		t.Fatal("lost selected Mod")
	}
	keyboard(w, tcell.KeyEscape)
	w.menuAt("Mods")
	manageOption(t, w, modSetup)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Other failure") {
		t.Fatal("global activity lost")
	}
}

func TestPausedModPath(t *testing.T) {
	p := newPointerTest(t, "Chat")
	w := p.workspace
	p.screen.SetSize(40, 14)
	path := "/demo-problem/panels/pulse/mod.json"
	w.mods.entries = []mod.Entry{{Path: path, Problem: "Unknown dashboard component"}}
	w.mods.path = path
	w.menuAt(modDetailMenu)
	manageOption(t, w, "View details")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "mod.json") {
		t.Error("path broke across the filename")
	}
}
