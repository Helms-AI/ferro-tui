package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyRepairGuards(t *testing.T) {
	for _, mode := range []string{"changed source", "changed replacement"} {
		t.Run(mode, func(t *testing.T) {
			w, unrelated := offlineRevisionFixture(t, "chat")
			for _, item := range []struct {
				id, name  string
				component mod.Component
			}{
				{"desk", "Desk", mod.Component{Kind: "metrics", Value: "dashboard:missing"}},
				{"pulse", "Pulse", mod.Component{Kind: "metric", Binding: string(lastTest)}},
			} {
				board, err := mod.Dashboard(item.name, []mod.Component{item.component})
				if err != nil {
					t.Fatal(err)
				}
				board.ID, board.Name = item.id, item.name
				if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
					t.Fatal(err)
				}
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 3 {
				t.Fatal("missing saved dashboards", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			source, target := w.modNamed("desk"), w.modNamed("pulse")
			wantSource, wantTarget := source.Source, target.Source
			const request = "Show dependencies for dashboard Desk"
			w.draft.set(request)
			w.attachment = "private notes"
			keyboard(w, tcell.KeyEnter)
			if rows := w.options(); w.menu != dependenciesMenu || len(rows) != 1 || !strings.Contains(rows[0].label, "missing") {
				t.Fatal("missing shared metric reference", w.menu, w.notice)
			}
			if mode == "changed source" {
				wantSource += " "
				if err := os.WriteFile(source.Path, []byte(wantSource), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyCtrlR)
			if mode == "changed source" {
				if w.menu == replacementMenu || w.notice == "" {
					t.Fatal("expected a stale source warning before replacement", w.menu, w.notice)
				}
			} else {
				if rows := w.options(); w.menu != replacementMenu || len(rows) != 1 || rows[0].label != "Pulse" {
					t.Fatal("expected only the dashboard with a usable metric", w.menu, w.notice)
				}
				wantTarget += " "
				if err := os.WriteFile(target.Path, []byte(wantTarget), 0600); err != nil {
					t.Fatal(err)
				}
				w.notice = ""
				keyboard(w, tcell.KeyEnter)
				if w.notice == "" {
					t.Fatal("missing stale replacement warning")
				}
			}
			b := &w.mods.builder
			if w.menu == builderMenu || b.history.Revision() != 0 || b.original != nil || b.request.Prompt != "" || b.replies != nil || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || w.draft.text() != request || w.attachment != "private notes" {
				t.Fatal("stale repair staged work, dispatched or changed Chat", w.menu, w.notice)
			}
			if string(mustRead(t, source.Path)) != wantSource || string(mustRead(t, target.Path)) != wantTarget || !unrelated.Current() {
				t.Fatal("stale repair wrote a dashboard")
			}
		})
	}
}
