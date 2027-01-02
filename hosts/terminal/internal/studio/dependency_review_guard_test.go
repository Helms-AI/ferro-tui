package studio

import (
	"os"
	"reflect"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyReviewGuards(t *testing.T) {
	for _, mode := range []string{"target appeared", "owner changed"} {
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
			keyboard(w, tcell.KeyCtrlN)
			if w.menu != dashboardStarterMenu {
				t.Fatal("expected dashboard starter picker", w.menu, w.notice)
			}
			typeText(w, "Project Pulse")
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			before, ok := b.history.Current()
			if !ok || w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || modID(before.Title) != "release" {
				t.Fatal("expected missing dashboard preview", w.menu, w.notice)
			}
			expected := owner.Source
			if mode == "owner changed" {
				expected += " "
				if err := os.WriteFile(owner.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				target, err := mod.Dashboard("Team release", []mod.Component{{Kind: "text", Value: "Already here"}})
				if err != nil {
					t.Fatal(err)
				}
				target.ID, target.Name = "release", "Team release"
				if err := w.modCatalog().Create(t.TempDir(), target); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil || len(entries) != 2 {
					t.Fatal("expected both dashboards after refresh", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
				if w.modNamed("release") == nil {
					t.Fatal("missing newly registered target")
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyCtrlS)
			if w.menu == wizardMenu {
				t.Errorf("stale dependency opened save review for %q", w.mods.wizard.manifest().ID)
			}
			after, ok := b.history.Current()
			if w.menu != builderMenu || w.notice == "" || !ok || b.stage != builderChat || b.history.Revision() != 1 || !reflect.DeepEqual(after, before) || !reflect.DeepEqual(b.preview.entry.Manifest, before) {
				t.Error("expected unchanged editable draft and guidance", w.menu, w.notice)
			}
			if mode == "target appeared" && !w.modNamed("release").Current() {
				t.Fatal("overwrote the newly registered dashboard")
			}
			files, err := os.ReadDir(w.prefs.ModDirectory)
			if err != nil || len(files) != 0 || string(mustRead(t, owner.Path)) != expected || w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("review wrote, changed Chat or dispatched work", err, w.notice)
			}
		})
	}
}
