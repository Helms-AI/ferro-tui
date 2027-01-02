package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardShortcutMatch(t *testing.T) {
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: "First", Shortcut: "f", Children: []mod.Component{{Kind: "text", Value: "First page"}}},
		{Kind: "group", Label: "Next", Shortcut: "n", Children: []mod.Component{{Kind: "text", Value: "Next page"}}},
	}}}}}
	var d dashboardView
	draw := func(focus bool) string {
		screen := composerScreen(t, 14, 3)
		d.draw(&workspace{}, painter{screen, defaults().palette(), 14, 3}, rect{0, 0, 14, 3}, e, focus, true)
		screen.Show()
		return screenText(screen)
	}
	next := tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModNone)
	draw(false)
	if d.hasVisibleShortcut(next) {
		t.Fatal("unfocused preview claimed shortcut")
	}
	draw(true)
	for _, k := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, 'q', 0),
		tcell.NewEventKey(tcell.KeyRune, 'N', 0),
		tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModAlt),
		tcell.NewEventKey(tcell.KeyRune, 'N', tcell.ModShift),
		tcell.NewEventKey(tcell.KeyRune, 'n', tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyEnter, 'n', 0),
	} {
		if d.hasVisibleShortcut(k) {
			t.Errorf("matched %s", k.Name())
		}
	}
	d.scroll = 1
	if d.hasVisibleShortcut(next) {
		t.Fatal("scrolled strip claimed shortcut")
	}
	d.scroll = 0
	if !d.hasVisibleShortcut(next) || !d.hasVisibleShortcut(next) || !strings.Contains(draw(true), "First page") {
		t.Fatal("matching must leave the compact preview unchanged")
	}
	if d.key(next) != "" || d.hasVisibleShortcut(next) {
		t.Fatal("stale shortcut after tab change")
	}
	if got := draw(true); !strings.Contains(got, "Next page") {
		t.Fatal(got)
	}
}
