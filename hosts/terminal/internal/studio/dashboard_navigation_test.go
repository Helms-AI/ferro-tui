package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardLocalNavigation(t *testing.T) {
	for _, mode := range []string{"paused", "saved", "workflows", "workflow mouse", "workflow busy", "stale", "preview", "mouse"} {
		t.Run(mode, func(t *testing.T) {
			dest, title := "mods.paused", pausedModsMenu
			if mode == "saved" {
				dest, title = "dashboards.saved", dashboardLibrary
			}
			if strings.HasPrefix(mode, "workflow") {
				dest, title = "workflows.saved", workflowLibrary
			}
			m, err := mod.Dashboard("Navigator", []mod.Component{{Kind: "navigate", Value: dest}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "navigator", "Navigator"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			screen := composerScreen(t, 100, 26)
			if mode == "preview" {
				var view dashboardView
				view.draw(w, painter{screen, defaults().palette(), 100, 26}, rect{0, 0, 40, 10}, &e, true, true)
				if view.selection() >= 0 || view.click(1, 0) != "" {
					t.Fatal("preview navigates")
				}
				return
			}
			w.paint(screen)
			if !strings.Contains(screenText(screen), title) {
				t.Fatal("destination missing", screenText(screen))
			}
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "workflow busy" {
				w.busy = "pending"
			}
			if mode == "mouse" || mode == "workflow mouse" {
				v := w.active().dashboardFor(&e)
				w.dashboardAction(&e, v.click(2, 0))
			} else {
				keyboard(w, tcell.KeyEnter)
			}
			if mode == "workflow busy" {
				if w.menu != "" || w.busy != "pending" || !strings.Contains(w.notice, "pending requests") {
					t.Fatal("pending turn disturbed", w.menu, w.notice)
				}
				return
			}
			if w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 {
				t.Fatal("navigation dispatched a command")
			}
			if mode == "stale" {
				if w.menu != "" || !strings.Contains(w.notice, "changed") {
					t.Fatal("stale navigation", w.notice)
				}
				return
			}
			if w.menu != title {
				t.Fatal("wrong menu", w.menu, w.notice)
			}
		})
	}
}

func TestNavigationLabelAdaptsToWidth(t *testing.T) {
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "navigate", Value: "mods.paused"}}}}
	w := fixture(t)
	screen := composerScreen(t, 60, 12)
	for _, test := range []struct {
		cols    int
		preview bool
		want    string
	}{
		{42, false, "↵ Open Paused Mods"}, {17, false, "↵ Paused Mods"}, {17, true, "Paused Mods"}, {42, true, "Open Paused Mods · Preview"},
	} {
		var d dashboardView
		d.draw(w, painter{screen, defaults().palette(), 60, 12}, rect{0, 0, test.cols, 6}, e, true, test.preview)
		if len(d.cells) != 1 || d.cells[0].text != test.want || width(d.cells[0].text) > d.cells[0].cols-1 {
			t.Errorf("%d preview %v: %v", test.cols, test.preview, d.cells)
		}
	}
}
