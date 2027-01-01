package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestChatDependencyFlow(t *testing.T) {
	for _, tc := range []struct{ kind, id, menu, starter string }{
		{"workflow", "release-gate", starterMenu, "Mission planning"},
		{"dashboard", "daily-summary", dashboardStarterMenu, "Git dashboard"},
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
			request := "Create missing " + tc.kind + " " + tc.id + " for dashboard Desk"
			w.draft.set(request)
			w.attachment = "private notes"
			b := &w.mods.builder
			checkLocal := func() {
				t.Helper()
				if !saved.Current() || w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
					t.Fatal("unexpected source change, dispatch or Chat change", w.notice)
				}
				if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 1 {
					t.Fatal("unexpected registration or write", err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != tc.menu || !w.localDashboardRequest(request) || b.history.Revision() != 0 {
				t.Fatal("expected local starter picker for missing dependency", w.menu, w.notice)
			}
			checkLocal()
			typeText(w, tc.starter)
			if rows := w.options(); len(rows) != 1 || rows[0].label != tc.starter {
				t.Fatal("missing built-in starter", tc.starter)
			}
			keyboard(w, tcell.KeyEnter)
			preview := b.preview.entry
			if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || preview.Title != tc.id {
				t.Fatal("expected independent preview for missing target", w.menu, preview.Title, w.notice)
			}
			if tc.kind == "workflow" {
				if preview.SchemaVersion != 1 || len(preview.Fields) != 4 || preview.Fields[0].ID != "objective" || len(preview.Commands) != 1 || preview.Commands[0].Action != "render" {
					t.Fatal("expected local mission workflow")
				}
			} else if preview.SchemaVersion != 2 || len(preview.ProjectedMetrics()) == 0 {
				t.Fatal("expected a dashboard supplying metrics")
			}
			checkLocal()
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.mods.wizard.manifest().ID != tc.id {
				t.Fatal("expected save review for missing target ID", w.menu, w.notice)
			}
			checkLocal()
		})
	}
}
