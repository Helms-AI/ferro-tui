package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestCreateMissingMetricDashboard(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "metrics", Value: "dashboard:daily-summary"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Show dependencies for dashboard Desk"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	for cols := 40; cols <= 96; cols++ {
		h := w.footer(cols)
		if !strings.Contains(h, "^N New") && !strings.Contains(h, "Ctrl+N New") || !strings.Contains(h, "Ctrl+R Repair") || width(h) > cols-2 {
			t.Fatalf("width %d %q", cols, h)
		}
	}
	keyboard(w, tcell.KeyCtrlN)
	if w.menu != dashboardStarterMenu {
		t.Fatal(w.menu, w.notice)
	}
	for _, row := range w.options() {
		if row.label == "Workspace launcher" {
			row.choose()
			if w.menu != dashboardStarterMenu || w.notice == "" {
				t.Fatal("accepted source without metrics")
			}
			break
		}
	}
	typeText(w, "Git")
	if len(w.options()) == 0 {
		t.Fatal("missing git dashboard")
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "daily-summary" || len(b.preview.entry.ProjectedMetrics()) == 0 || w.draft.text() != request || !e.Current() {
		t.Fatal("expected local source preview", w.menu, w.notice)
	}
}
