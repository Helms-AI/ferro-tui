package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestSavedTabsFlow(t *testing.T) {
	const prefix = "Create a dashboard called Ops with tabs from saved dashboards "
	for _, tc := range []struct{ name, sources string }{
		{"ordered", "Desk and Pulse"},
		{"stale second", "Desk and Pulse"},
		{"duplicate source", "Desk and release-room"},
		{"duplicate title", "Desk and Pulse"},
		{"missing", "Desk and Missing"},
		{"built-in only", "Desk and Git dashboard"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first, err := mod.Dashboard("Release overview", []mod.Component{{Kind: "metric", Binding: "git.branch"}})
			if err != nil {
				t.Fatal(err)
			}
			first.ID, first.Name = "release-room", "Desk"
			title := "Build quality"
			if tc.name == "duplicate title" {
				title = "Release overview"
			}
			second, err := mod.Dashboard(title, []mod.Component{{Kind: "button", Action: "test"}})
			if err != nil {
				t.Fatal(err)
			}
			second.ID, second.Name = "build-checks", "Pulse"
			w, desk := withMod(t, first, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			if err := w.modCatalog().Create(t.TempDir(), second); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("expected two saved dashboards", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			pulse := w.modNamed(second.ID)
			source := pulse.Source
			if tc.name == "stale second" {
				source += " "
				if err := os.WriteFile(pulse.Path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.prefs.ModDirectory = t.TempDir()
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.Agent = "offline"
			w.agents = nil
			w.attachment = "private notes"
			request := prefix + tc.sources
			w.draft.set(request)
			b := &w.mods.builder
			checkLocal := func() {
				t.Helper()
				if w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.parallel.busy() {
					t.Fatal("unexpected dispatch or lost context", w.notice)
				}
				if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 2 || !desk.Current() || string(mustRead(t, pulse.Path)) != source {
					t.Fatal("unexpected registration or write", err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if !w.localDashboardRequest(request) {
				t.Error("saved tab creation could escape local routing")
			}
			checkLocal()
			if tc.name != "ordered" {
				if w.menu != "" || w.draft.text() != request || w.notice == "" || strings.Contains(w.notice, "Choose an agent") || strings.Contains(w.notice, "Select an agent") || b.history.Revision() != 0 {
					t.Fatal("expected local rejection without partial preview or changed request", w.menu, w.notice)
				}
				return
			}
			initial, err := mod.Dashboard("Ops", first.View)
			if err != nil {
				t.Fatal(err)
			}
			combined, err := mod.Dashboard("Ops", []mod.Component{{Kind: "tabs", Children: []mod.Component{
				{Kind: "group", Label: first.Title, Children: first.View},
				{Kind: "group", Label: second.Title, Children: second.View},
			}}})
			if err != nil {
				t.Fatal(err)
			}
			check := func(revision uint64, want mod.Manifest) {
				t.Helper()
				if w.menu != builderMenu || b.original != nil || b.history.Revision() != revision || w.draft.text() != "" || !reflect.DeepEqual(b.preview.entry.Manifest, want) {
					t.Fatalf("expected ordered saved dashboard preview at revision %d, got %d %s %s", revision, b.history.Revision(), w.menu, w.notice)
				}
				checkLocal()
			}
			check(2, combined)
			keyboard(w, tcell.KeyCtrlZ)
			check(3, initial)
			keyboard(w, tcell.KeyCtrlY)
			check(4, combined)
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || w.mods.wizard.step != 5 {
				t.Fatal("expected save review", w.menu, w.notice)
			}
			review := w.mods.wizard.manifest()
			if review.ID != "ops" || review.Title != "Ops" || !reflect.DeepEqual(review.View, combined.View) {
				t.Fatal("review changed name or original tab labels")
			}
			checkLocal()
		})
	}
}
