package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestCreateDependencyGuards(t *testing.T) {
	for _, mode := range []string{"owner changed", "target appeared"} {
		t.Run(mode, func(t *testing.T) {
			board, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "dashboard:release"}})
			if err != nil {
				t.Fatal(err)
			}
			board.ID, board.Name = "desk", "Desk"
			w, owner := withMod(t, board, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.prefs.ModDirectory = t.TempDir()
			w.layout, w.focus = node{Pane: "chat"}, 0
			const request = "Show dependencies for dashboard Desk"
			w.draft.set(request)
			w.attachment = "private notes"
			keyboard(w, tcell.KeyEnter)
			if rows := w.options(); w.menu != dependenciesMenu || len(rows) != 1 || !strings.Contains(rows[0].label, "release") || rows[0].detail != "Missing" {
				t.Fatal("expected missing dashboard dependency", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyCtrlN)
			if w.menu != dashboardStarterMenu {
				t.Fatal("missing dashboard starter picker", w.menu, w.notice)
			}
			typeText(w, "Project Pulse")
			if rows := w.options(); len(rows) != 1 || !strings.Contains(rows[0].label, "Project Pulse") {
				t.Fatal("missing built-in starter")
			}
			expected := owner.Source
			if mode == "owner changed" {
				expected += " "
				if err := os.WriteFile(owner.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				target, err := mod.Dashboard("Release", []mod.Component{{Kind: "text", Value: "Already here"}})
				if err != nil {
					t.Fatal(err)
				}
				target.ID, target.Name = "release", "Release"
				if err := w.modCatalog().Create(t.TempDir(), target); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil || len(entries) != 2 {
					t.Fatal("expected refreshed dashboard pair", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
				if w.modNamed("release") == nil {
					t.Fatal("target missing after rescan")
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.notice == "" || w.menu == builderMenu || w.menu == wizardMenu || b.history.Revision() != 0 || b.original != nil {
				t.Fatal("stale creation did not stop before preview", w.menu, w.notice)
			}
			if mode == "target appeared" && !w.modNamed("release").Current() {
				t.Fatal("changed the newly registered dashboard")
			}
			files, err := os.ReadDir(w.prefs.ModDirectory)
			if err != nil || len(files) != 0 || string(mustRead(t, owner.Path)) != expected || w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("stale creation wrote, changed Chat or dispatched work", err, w.notice)
			}
		})
	}
}
