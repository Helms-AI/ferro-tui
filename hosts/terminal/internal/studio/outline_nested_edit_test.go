package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestNestedOutlineEdit(t *testing.T) {
	summary := mod.Component{Kind: "group", Label: "Home", Children: []mod.Component{{Kind: "text", Value: "Not selected"}}}
	tabs := func(label string, items ...mod.Component) mod.Component {
		return mod.Component{Kind: "tabs", Children: []mod.Component{summary, {Kind: "group", Label: label, Children: items}}}
	}
	m, err := mod.Dashboard("Nested", []mod.Component{tabs("Quality", tabs("Checks", mod.Component{Kind: "text", Value: "Status"}, mod.Component{Kind: "button", Action: "test"}))})
	if err != nil {
		t.Fatal(err)
	}
	m.Name, m.ID = "Nested", "nested"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.inspectDashboard(e)
	keyboard(w, tcell.KeyEnd)
	typeText(w, "/")
	screen := composerScreen(t, 120, 32)
	w.paint(screen)
	b := &w.mods.builder
	if w.menu != builderMenu || b.focus || !strings.Contains(screenText(screen), "Run tests · Preview") || b.preview.dashboard.selected != "/0/1/0" {
		t.Fatal("lost selected nested tab", w.menu, b.preview.dashboard.tabs)
	}
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "Status") || strings.Contains(screenText(screen), "Not selected") || w.confirm != nil || !e.Current() {
		t.Fatal("wrong tab after removal", w.notice)
	}
}
