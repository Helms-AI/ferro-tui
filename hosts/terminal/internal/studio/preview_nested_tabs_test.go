package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPreviewNestedTabShift(t *testing.T) {
	w := fixture(t)
	nested := previewSections(t, "Logs", "Deep selection").View[1]
	group := func(label string, child mod.Component) mod.Component {
		return mod.Component{Kind: "group", Label: label, Children: []mod.Component{child}}
	}
	a := group("Summary", mod.Component{Kind: "text", Value: "Home"})
	b := group("Detail", nested)
	makeView := func(children ...mod.Component) mod.Manifest {
		m, err := mod.Dashboard("Nested", []mod.Component{{Kind: "tabs", Children: children}})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	var v draftPreview
	d := &v.dashboard
	draw := func() string { return dashboardScreen(t, d, w, &v.entry, 60, 10, true) }
	v.update(makeView(a, b))
	draw()
	dashboardKey(d, tcell.KeyRight)
	draw()
	dashboardKey(d, tcell.KeyDown)
	dashboardKey(d, tcell.KeyRight)
	if !strings.Contains(draw(), "Deep selection") || d.selected != "/0/1/0" {
		t.Fatal("setup", d.selected)
	}
	for i, m := range []mod.Manifest{makeView(b), makeView(a, b)} {
		v.update(m)
		want := []string{"/0/0/0", "/0/1/0"}[i]
		if d.selected != want || len(d.cells) != 0 || len(d.shortcuts) != 0 || !strings.Contains(draw(), "Deep selection") {
			t.Fatal("lost nested selection", i, d.selected, d.tabs)
		}
	}
	other := group("Detail", mod.Component{Kind: "text", Value: "Unrelated"})
	for _, pair := range [][2]mod.Manifest{
		{makeView(a, b), makeView(a, b, other)},
		{makeView(a, b, other), makeView(a, b)},
		{makeView(a, b), makeView(a)},
		{makeView(a, b), makeView(b, a)},
	} {
		v.update(pair[0])
		d.tabs = map[string]int{"/0": 1, "/0/1/0": 1}
		d.selected = "/0/1/0"
		d.scroll = 2
		v.update(pair[1])
		if d.selected != "" || len(d.tabs) != 0 || d.scroll != 0 {
			t.Fatal("ambiguous or missing heading inherited selection", d.tabs)
		}
	}
}
