package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyTemplateGuards(t *testing.T) {
	for _, name := range []string{"Git dashboard", "Workspace launcher", "Unknown", "Git", "Git dashboard then publish"} {
		t.Run(name, func(t *testing.T) {
			m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "metrics", Value: "dashboard:pulse"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, owner := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.prefs.ModDirectory = t.TempDir()
			w.layout, w.focus = node{Pane: "chat"}, 0
			request := "Create missing dashboard pulse for dashboard Desk using template " + name
			w.draft.set(request)
			w.attachment = "private notes"
			w.notice = ""
			if !w.localDashboardRequest(request) {
				t.Error("template request could escape follow-up routing")
			}
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if name == "Git dashboard" {
				templates, err := mod.DashboardTemplates()
				if err != nil {
					t.Fatal(err)
				}
				var expected []mod.Component
				for _, template := range templates {
					if template.Title == name {
						expected = template.View
						break
					}
				}
				if w.menu != builderMenu || b.history.Revision() != 1 || b.original != nil || b.preview.entry.Title != "pulse" || len(b.preview.entry.ProjectedMetrics()) == 0 || !reflect.DeepEqual(b.preview.entry.View, expected) {
					t.Error("expected direct Git dashboard preview for pulse", w.menu, w.notice)
				}
			} else if w.menu != "" || b.history.Revision() != 0 || w.notice == "" || strings.Contains(w.notice, "Select an agent") || strings.Contains(w.notice, "Choose an agent") {
				t.Error("expected local correction without opening a preview or picker", w.menu, w.notice)
			}
			files, err := os.ReadDir(w.prefs.ModDirectory)
			if err != nil || len(files) != 0 || len(w.mods.entries) != 1 || !owner.Current() || w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("template request wrote, changed Chat or dispatched work", err, w.notice)
			}
		})
	}
}
