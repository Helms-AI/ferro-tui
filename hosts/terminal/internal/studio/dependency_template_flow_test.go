package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyTemplateFlow(t *testing.T) {
	for _, tc := range []struct{ kind, id, starter string }{
		{"workflow", "release-gate", "Mission planning"},
		{"dashboard", "daily-summary", "Git dashboard"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			m, err := mod.Dashboard("Desk", []mod.Component{
				{Kind: "metrics", Value: "dashboard:daily-summary"},
				{Kind: "navigate", Value: "workflow:release-gate"},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.prefs.ModDirectory = t.TempDir()
			w.prefs.Agent = "offline"
			w.agents = nil
			w.layout, w.focus = node{Pane: "chat"}, 0
			request := "Create missing " + tc.kind + " " + tc.id + " for dashboard Desk using template " + tc.starter
			w.draft.set(request)
			w.attachment = "private notes"
			b := &w.mods.builder
			checkLocal := func() {
				t.Helper()
				if w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
					t.Fatal("unexpected source change, dispatch or Chat change", w.notice)
				}
				if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 1 {
					t.Fatal("unexpected registration or write", err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			preview := b.preview.entry
			if !w.localDashboardRequest(request) || w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || preview.Title != tc.id {
				t.Fatal("expected independent preview for missing target", w.menu, preview.Title, w.notice)
			}
			if tc.kind == "workflow" {
				want, err := mod.StarterDraft(tc.starter, tc.id)
				if err != nil || !reflect.DeepEqual(preview.Manifest, want) {
					t.Fatal("expected renamed Mission planning workflow", err)
				}
			} else {
				templates, err := mod.DashboardTemplates()
				if err != nil {
					t.Fatal(err)
				}
				var want []mod.Component
				for _, template := range templates {
					if template.Title == tc.starter {
						want = template.View
					}
				}
				if want == nil || !reflect.DeepEqual(preview.View, want) {
					t.Fatal("expected Git dashboard contents")
				}
			}
			checkLocal()
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.mods.wizard.manifest().ID != tc.id {
				t.Fatal("expected save review for missing target ID", w.menu, w.notice)
			}
			checkLocal()
			screen := composerScreen(t, 110, 32)
			w.paint(screen)
			if text := screenText(screen); !saved.Current() || !strings.Contains(text, "Referenced by Desk") || !strings.Contains(text, "Enter Keep") {
				t.Fatal("expected dependency review for Desk")
			}
			changed := saved.Source + " "
			if err := os.WriteFile(saved.Path, []byte(changed), 0600); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.notice = ""
			w.paint(screen)
			if text := screenText(screen); !strings.Contains(text, "Dashboard changed") || strings.Contains(text, "Enter Keep") {
				t.Fatal("missing source change warning")
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != wizardMenu || string(mustRead(t, saved.Path)) != changed {
				t.Fatal("expected stale save to stay blocked")
			}
			checkLocal()

		})
	}
}
