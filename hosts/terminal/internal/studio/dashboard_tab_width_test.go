package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardTabWidthRedistribution(t *testing.T) {
	tab := func(label, key, body string) mod.Component {
		return mod.Component{Kind: "group", Label: label, Shortcut: key, Children: []mod.Component{{Kind: "text", Value: body}}}
	}
	board, err := mod.Dashboard("Release", []mod.Component{{Kind: "tabs", Children: []mod.Component{
		tab("Git", "g", "Branch view"),
		tab("東京 Release checklist", "r", "Checklist view"),
		tab("API", "a", "Contract view"),
	}}})
	if err != nil {
		t.Fatal(err)
	}
	e := &mod.Entry{Manifest: board}
	labels := []string{"[g] Git", "[r] 東京 Release checklist", "[a] API"}
	// Reserve the scrollbar and one focus cell per tab.
	cols := 1
	for _, label := range labels {
		cols += 1 + width(label)
	}
	var d dashboardView
	draw := func(active int, body string) {
		t.Helper()
		text := dashboardScreen(t, &d, &workspace{}, e, cols, 5, false)
		if !strings.Contains(text, body) || len(d.cells) < len(labels) || d.selection() != active {
			t.Fatal("wrong active tab", text)
		}
		for i, label := range labels {
			cell := d.cells[i]
			if cell.text != label || cell.cols < 1+width(label) || cell.x+cell.cols > cols-1 {
				t.Errorf("wanted full tab %q at width %d, got %q in %d cells", label, cols, cell.text, cell.cols)
			}
		}
	}
	draw(0, "Branch view")
	d.key(tcell.NewEventKey(tcell.KeyRune, 'r', tcell.ModNone))
	draw(1, "Checklist view")
	// The last displayed character of the long title belongs to its own tab.
	longEnd := width(labels[0]) + 1 + width(labels[1])
	dashboardKey(&d, tcell.KeyRight)
	draw(2, "Contract view")
	if d.click(longEnd, 0) != "" {
		t.Fatal("tab click dispatched an action")
	}
	draw(1, "Checklist view")
}
