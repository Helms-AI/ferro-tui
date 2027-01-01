package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func previewSections(t *testing.T, label, detail string) mod.Manifest {
	t.Helper()
	m, err := mod.Dashboard("Summary", []mod.Component{
		{Kind: "list", Rows: [][]string{{"A"}, {"B"}, {"C"}, {"D"}}},
		{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "First", Shortcut: "f", Children: []mod.Component{{Kind: "text", Value: "Overview"}}},
			{Kind: "group", Label: label, Shortcut: "d", Children: []mod.Component{{Kind: "text", Value: detail}, {Kind: "button", Action: "test"}}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestModPreviewStateFollowsEditsAndUndo(t *testing.T) {
	w := fixture(t)
	b := &w.mods.builder
	w.menuAt(builderMenu)
	old := previewSections(t, "Details", "Original")
	next := previewSections(t, "Details", "Revised")
	if err := b.history.Push(old); err != nil {
		t.Fatal(err)
	}
	v := &b.preview
	v.update(old)
	d := &v.dashboard
	draw := func() string { return dashboardScreen(t, d, w, &v.entry, 48, 3, true) }
	draw()
	dashboardKey(d, tcell.KeyEnd)
	draw()
	dashboardKey(d, tcell.KeyRight)
	if !strings.Contains(draw(), "Original") || d.scroll == 0 || d.selected == "" || len(d.shortcuts) == 0 {
		t.Fatal("did not reach scrolled tab")
	}
	scroll, selected := d.scroll, d.selected
	check := func(value string) {
		t.Helper()
		if len(d.cells) != 0 || len(d.shortcuts) != 0 || d.click(2, 0) != "" {
			t.Fatal("old hit targets survived revision")
		}
		v.key(tcell.NewEventKey(tcell.KeyEnter, 0, 0))
		v.key(tcell.NewEventKey(tcell.KeyRune, 'f', 0))
		if got := draw(); !strings.Contains(got, value) || d.scroll != scroll || d.selected != selected || dashboardKey(d, tcell.KeyEnter) != "" {
			t.Fatalf("lost preview state %q, scroll %d, selected %q", got, d.scroll, d.selected)
		}
	}
	if err := b.history.Push(next); err != nil {
		t.Fatal(err)
	}
	v.update(next)
	check("Revised")
	keyboard(w, tcell.KeyCtrlZ)
	check("Original")
	keyboard(w, tcell.KeyCtrlY)
	check("Revised")
	v.update(previewSections(t, "Other", "Unrelated"))
	if d.selected != "" || d.scroll != 0 || len(d.tabs) != 0 || len(d.shortcuts) != 0 || len(d.cells) != 0 {
		t.Fatal("incompatible tab inherited selection")
	}
}

func TestModPreviewStateDropsHiddenControls(t *testing.T) {
	m := previewSections(t, "Details", "Original")
	var v draftPreview
	v.update(m)
	d := &v.dashboard
	d.tabs = map[string]int{"/1": 1, "/3": 2}
	d.selected = "/1/1/1:test"
	d.scroll = 3
	v.update(m)
	if d.selected != "" || d.tabs["/1"] != 1 || len(d.tabs) != 1 {
		t.Fatal("retained an action or obsolete strip", d.selected, d.tabs)
	}
	m.ID, m.Name = "other", "Other"
	v.update(m)
	if len(d.tabs) != 0 || d.selected != "" || d.scroll != 0 {
		t.Fatal("new identity inherited a preview")
	}
}
