package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyBrowserGuards(t *testing.T) {
	for _, mode := range []string{"current", "changed dashboard", "chained request"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Planning", []mod.Component{{Kind: "navigate", Value: "workflow:brief"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "planning-room", "Desk"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			request := "What does dashboard Desk depend on?"
			if mode == "chained request" {
				request = "Show dependencies for dashboard Desk then publish"
			}
			w.draft.set(request)
			w.attachment = "private notes"
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			if !w.localDashboardRequest(request) {
				t.Error("dependency request could escape local routing")
			}
			expected := e.Source
			if mode == "chained request" {
				if w.menu != "" || w.notice == "" || strings.Contains(w.notice, "Select an agent") {
					t.Fatal("expected local dependency guidance", w.menu, w.notice)
				}
			} else {
				if w.menu != "Dashboard dependencies" || len(w.options()) != 1 {
					t.Fatal("missing dashboard dependencies", w.menu, w.notice)
				}
				if mode == "changed dashboard" {
					expected += " "
					if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
						t.Fatal(err)
					}
				}
				w.notice = ""
				keyboard(w, tcell.KeyEnter)
				if mode == "changed dashboard" {
					if w.menu == dashboardUsageMenu || w.notice == "" {
						t.Fatal("stale source reached reverse usage or lacked feedback", w.menu, w.notice)
					}
				} else if w.menu != dashboardUsageMenu || len(w.options()) != 1 || w.options()[0].label != "Desk" {
					t.Fatal("expected reverse usage of missing workflow", w.menu, w.notice)
				}
			}
			if string(mustRead(t, e.Path)) != expected || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || w.mods.builder.history.Revision() != 0 {
				t.Fatal("lookup wrote, dispatched work or changed private Chat", w.notice)
			}
		})
	}
}
