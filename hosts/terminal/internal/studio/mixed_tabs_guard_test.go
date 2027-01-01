package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMixedTabsGuards(t *testing.T) {
	for _, mode := range []string{"selection limit", "same name and ID"} {
		t.Run(mode, func(t *testing.T) {
			saved, err := mod.Dashboard("Git dashboard", []mod.Component{{Kind: "text", Value: "Private project"}})
			if err != nil {
				t.Fatal(err)
			}
			saved.Name, saved.ID = "Git dashboard", "git-dashboard"
			w, e := withMod(t, saved, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			const request = "Create a dashboard called My desk from a template"
			w.draft.set(request)
			w.attachment = "private notes"
			keyboard(w, tcell.KeyEnter)
			if w.menu != dashboardStarterMenu {
				t.Fatal("missing template picker", w.menu, w.notice)
			}
			l := &w.mods.launcher
			if mode == "same name and ID" {
				typeText(w, "git-dashboard")
				if rows := w.options(); len(rows) != 2 || rows[0].detail != "Built-in" || rows[1].detail != "Saved · git-dashboard" {
					t.Fatal("expected distinct saved and built-in rows")
				}
				keyboard(w, tcell.KeyTab)
				keyboard(w, tcell.KeyDown)
				keyboard(w, tcell.KeyTab)
				if len(l.marked) != 2 || l.marked[0].id != e.ID || l.marked[0].path != "" || !l.marked[1].matches(&e) {
					t.Fatal("identical names and IDs must be independently selectable")
				}
				keyboard(w, tcell.KeyUp)
				keyboard(w, tcell.KeyTab)
				if len(l.marked) != 1 || !l.marked[0].matches(&e) {
					t.Fatal("unmarking the built-in also removed the saved dashboard")
				}
			} else {
				toggle := func(id string) {
					t.Helper()
					keyboard(w, tcell.KeyCtrlU)
					typeText(w, id)
					if len(w.options()) != 1 {
						t.Fatal("expected one dashboard for", id)
					}
					w.notice = ""
					keyboard(w, tcell.KeyTab)
				}
				for i, id := range []string{"agent-monitor", "project-pulse", "tool-readiness", "test-monitor"} {
					toggle(id)
					if len(l.marked) != i+1 || l.marked[i].id != id {
						t.Fatal("lost selection across filters", id, w.notice)
					}
				}
				before := slices.Clone(l.marked)
				toggle("mod-health")
				screen := composerScreen(t, 110, 28)
				w.paint(screen)
				if w.menu != dashboardStarterMenu || !slices.Equal(l.marked, before) || w.notice == "" || !strings.Contains(screenText(screen), w.notice) {
					t.Fatal("expected visible limit guidance without replacing a marked dashboard", screenText(screen))
				}
				toggle("project-pulse")
				if len(l.marked) != 3 {
					t.Fatal("could not unmark at the limit")
				}
				toggle("mod-health")
				if len(l.marked) != 4 || l.marked[3].id != "mod-health" {
					t.Fatal("could not add a replacement after unmarking")
				}
			}
			keyboard(w, tcell.KeyEsc)
			if w.menu != "" || len(w.mods.launcher.marked) != 0 || w.draft.text() != request || w.attachment != "private notes" || !e.Current() || w.busy != "" || w.confirm != nil || len(w.history) != 0 || w.mods.builder.history.Revision() != 0 {
				t.Fatal("cancel retained marks, dispatched or changed Chat")
			}
		})
	}
}
