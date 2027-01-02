package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyPathGuards(t *testing.T) {
	for _, mode := range []string{"cycle", "changed child"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.Agent = "offline"
			for _, board := range []struct{ id, name, target string }{{"alpha", "Alpha", "beta"}, {"beta", "Beta", "alpha"}} {
				m, err := mod.Dashboard(board.name, []mod.Component{{Kind: "navigate", Value: "dashboard:" + board.target}})
				if err != nil {
					t.Fatal(err)
				}
				m.ID, m.Name = board.id, board.name
				if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
					t.Fatal(err)
				}
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("expected two dashboards", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			child := w.modNamed("beta")
			expected := child.Source
			const request = "Show dependencies for dashboard Alpha"
			w.draft.set(request)
			w.attachment = "private notes"
			keyboard(w, tcell.KeyEnter)
			check := func(target string) {
				t.Helper()
				rows := w.options()
				if w.menu != dependenciesMenu || len(rows) != 1 || !strings.Contains(rows[0].label, target) {
					t.Fatalf("expected dependencies pointing to %s, got %s %v %s", target, w.menu, rows, w.notice)
				}
			}
			check("beta")
			if mode == "changed child" {
				expected += " "
				if err := os.WriteFile(child.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				keyboard(w, tcell.KeyTab)
				check("alpha")
			}
			w.notice = ""
			keyboard(w, tcell.KeyTab)
			if mode == "cycle" {
				check("alpha")
			} else {
				check("beta")
			}
			if w.notice == "" {
				t.Error("blocked navigation needs guidance")
			}
			if w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || !w.modNamed("alpha").Current() || string(mustRead(t, child.Path)) != expected {
				t.Fatal("dependency navigation wrote, dispatched work or changed Chat", w.notice)
			}
		})
	}
}
