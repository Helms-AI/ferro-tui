package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestOutlineSelection(t *testing.T) {
	m, err := mod.Dashboard("Review", []mod.Component{{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: "Local", Children: []mod.Component{{Kind: "text", Value: "private notes"}}},
		{Kind: "group", Label: "Delivery checks after the release candidate was built", Children: []mod.Component{{Kind: "button", Action: "build"}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "review", "Review"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.ready["build"] = true
	w.inspectDashboard(e)
	screen := composerScreen(t, 40, 14)
	draw := func() string {
		w.paint(screen)
		s := screenText(screen)
		if strings.Contains(s, "private notes") || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 {
			t.Fatal(s)
		}
		return s
	}
	if got := draw(); !strings.Contains(got, "▌ Tabs") {
		t.Fatal(got)
	}
	keyboard(w, tcell.KeyEnd)
	if got := draw(); !strings.Contains(got, "▌ Build project") || !strings.Contains(strings.ToLower(got), "approval") {
		t.Fatal(got)
	}
	keyboard(w, tcell.KeyUp)
	if got := draw(); !strings.Contains(got, "▌ Group") {
		t.Fatal(got)
	}
	keyboard(w, tcell.KeyHome)
	keyboard(w, tcell.KeyDown)
	if got := draw(); !strings.Contains(got, "▌ Group · Local") {
		t.Fatal(got)
	}
}
