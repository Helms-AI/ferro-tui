package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDirectEditNestedTabs(t *testing.T) {
	tab := func(label, key string, children ...mod.Component) mod.Component {
		return mod.Component{Kind: "group", Label: label, Shortcut: key, Children: children}
	}
	nested := mod.Component{Kind: "tabs", Children: []mod.Component{
		tab("Notes", "n", mod.Component{Kind: "text", Value: "Preview-only notes"}),
		tab("Checks", "c", mod.Component{Kind: "button", Action: "test"}, mod.Component{Kind: "navigate", Value: "runs.menu"}),
	}}
	m, err := mod.Dashboard("Nested", []mod.Component{{Kind: "tabs", Children: []mod.Component{
		tab("Home", "h", mod.Component{Kind: "text", Value: "Overview only"}),
		tab("Quality", "q", nested),
	}}})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Nested", "nested"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "mod", Mod: e.ID}, 0
	w.ready["test"] = true
	screen := composerScreen(t, 120, 32)
	w.paint(screen)
	typeText(w, "q")
	w.paint(screen)
	typeText(w, "c")
	w.paint(screen)
	live := w.active().dashboardFor(&e)
	if live.tabs["/0"] != 1 || live.tabs["/0/1/0"] != 1 || !strings.Contains(screenText(screen), "↵ Run tests") {
		t.Fatal("live nested selection not established")
	}
	typeText(w, "/")
	w.paint(screen)
	b := &w.mods.builder
	preview := &b.preview.dashboard
	if w.menu != builderMenu || !strings.Contains(screenText(screen), "Run tests · Preview") || preview.tabs["/0"] != 1 || preview.tabs["/0/1/0"] != 1 {
		t.Fatal("direct edit lost nested selection", w.menu, preview.tabs)
	}
	for _, cell := range preview.cells {
		if cell.action != "" || cell.target != "" && cell.count == 0 {
			t.Fatal("preview inherited a live action target")
		}
	}
	if !b.focus {
		keyboard(w, tcell.KeyTab)
		w.paint(screen)
	}
	typeText(w, "n")
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Preview-only notes") || preview.tabs["/0/1/0"] != 0 {
		t.Fatal("inner preview tab did not change")
	}
	typeText(w, "h")
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Overview only") || preview.tabs["/0"] != 0 {
		t.Fatal("outer preview tab did not change")
	}
	if live.tabs["/0"] != 1 || live.tabs["/0/1/0"] != 1 || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || !e.Current() {
		t.Fatal("preview affected live dashboard")
	}
}
