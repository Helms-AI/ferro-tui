package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"testing"
)

func TestOpenTasksLabelAdaptsToWidth(t *testing.T) {
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "navigate", Value: "tasks.open"}}}}
	w := fixture(t)
	screen := composerScreen(t, 60, 12)
	for _, test := range []struct {
		cols    int
		preview bool
		want    string
	}{
		{42, false, "↵ Show open tasks"}, {17, false, "↵ Open tasks"}, {17, true, "Open tasks"}, {42, true, "Show open tasks · Preview"},
	} {
		var d dashboardView
		d.draw(w, painter{screen, defaults().palette(), 60, 12}, rect{0, 0, test.cols, 6}, e, true, test.preview)
		if len(d.cells) != 1 || d.cells[0].text != test.want || width(d.cells[0].text) > d.cells[0].cols-1 {
			t.Errorf("%d preview %v: %v", test.cols, test.preview, d.cells)
		}
	}
}
