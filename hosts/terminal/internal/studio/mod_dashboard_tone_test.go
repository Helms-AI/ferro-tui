package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestModDashboardTone(t *testing.T) {
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{
		{Kind: "group", Label: "Heading", Tone: "accent", Children: []mod.Component{
			{Kind: "text", Value: "Normal"},
			{Kind: "text", Label: "Notes", Value: "Subtle", Tone: "muted"},
		}},
		{Kind: "text", Value: "Accent", Tone: "accent"},
		{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "Tab", Tone: "muted", Children: []mod.Component{{Kind: "text", Value: "Default", Tone: "default"}}},
		}},
	}}}
	screen := composerScreen(t, 55, 8)
	for _, theme := range spec.Themes {
		var d dashboardView
		d.draw(&workspace{}, painter{screen, theme, 55, 8}, rect{0, 0, 55, 8}, e, true, false)
		for row, want := range []string{theme.Accent, theme.Text, theme.Muted, theme.Muted, theme.Accent, theme.Muted, theme.Text} {
			_, _, style, _ := screen.GetContent(1, row)
			if got, _, _ := style.Decompose(); got != tcell.GetColor(want) {
				t.Errorf("theme %q row %d: got %v, want %v", theme.ID, row, got, want)
			}
		}
	}
}

func TestModDashboardShortcut(t *testing.T) {
	w := &workspace{commands: spec.Actions, ready: map[string]bool{"test": true}}
	var sections []mod.Component
	for _, name := range []string{"alpha", "beta", "gamma", "delta"} {
		sections = append(sections, mod.Component{Kind: "group", Label: name, Shortcut: name[:1], Children: []mod.Component{
			{Kind: "text", Value: "Inside " + name}, {Kind: "button", Action: "test"},
		}})
	}
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "tabs", Children: sections}}}}
	var d dashboardView
	draw := func(cols int, focus bool) string {
		screen := composerScreen(t, cols, 4)
		d.draw(w, painter{screen, defaults().palette(), cols, 4}, rect{0, 0, cols, 4}, e, focus, false)
		screen.Show()
		return screenText(screen)
	}
	key := func(r rune, mods tcell.ModMask) {
		if action := d.key(tcell.NewEventKey(tcell.KeyRune, r, mods)); action != "" {
			t.Fatalf("shortcut dispatched %s", action)
		}
	}
	draw(68, false)
	key('g', 0)
	if got := draw(68, true); !strings.Contains(got, "[g] gamma") || !strings.Contains(got, "Inside alpha") {
		t.Fatal(got)
	}
	key('G', 0)
	key('g', tcell.ModAlt)
	key('g', tcell.ModCtrl)
	if got := draw(24, true); !strings.Contains(got, "[a] alpha") || !strings.Contains(got, "Inside alpha") {
		t.Fatal(got)
	}
	dashboardKey(&d, tcell.KeyDown)
	key('g', 0)
	key('b', 0)
	if dashboardKey(&d, tcell.KeyEnter) != "" || d.click(1, 2) != "" {
		t.Fatal("stale action")
	}
	if got := draw(24, true); !strings.Contains(got, "[g] gamma") || !strings.Contains(got, "Inside gamma") {
		t.Fatal(got)
	}
	d.draw(w, painter{}, rect{}, nil, true, false)
	key('b', 0)
	if got := draw(68, true); !strings.Contains(got, "Inside gamma") {
		t.Fatal(got)
	}
}

func TestModDashboardShortcutOffscreen(t *testing.T) {
	w := &workspace{}
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{
		{Kind: "text", Value: "one\ntwo\nthree"},
		{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "One", Children: []mod.Component{{Kind: "text", Value: "First"}}},
			{Kind: "group", Label: "Two", Shortcut: "t", Children: []mod.Component{{Kind: "text", Value: "Second"}}},
		}},
	}}}
	var d dashboardView
	dashboardScreen(t, &d, w, e, 48, 3, false)
	d.key(tcell.NewEventKey(tcell.KeyRune, 't', 0))
	dashboardKey(&d, tcell.KeyEnd)
	if got := dashboardScreen(t, &d, w, e, 48, 3, false); !strings.Contains(got, "First") {
		t.Fatal(got)
	}
}
