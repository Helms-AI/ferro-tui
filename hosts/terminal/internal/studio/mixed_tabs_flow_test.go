package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMixedTabsFlow(t *testing.T) {
	git, err := mod.BundledDraft(mod.StarterRequest{SchemaVersion: 2, Template: "git-dashboard"})
	if err != nil {
		t.Fatal(err)
	}
	desk, err := mod.Dashboard("Release overview", []mod.Component{{Kind: "button", Action: "test"}})
	if err != nil {
		t.Fatal(err)
	}
	desk.ID, desk.Name = "release-room", "Desk"
	initial, err := mod.Dashboard("Ops", git.View)
	if err != nil {
		t.Fatal(err)
	}
	combined, err := mod.Dashboard("Ops", []mod.Component{{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: git.Title, Children: git.View},
		{Kind: "group", Label: desk.Title, Children: desk.View},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"combine", "stale"} {
		t.Run(mode, func(t *testing.T) {
			w, saved := withMod(t, desk, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.prefs.ModDirectory = t.TempDir()
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.Agent = "offline"
			w.agents = nil
			w.attachment = "private notes"
			const request = "Create a dashboard called Ops from a template"
			w.draft.set(request)
			b := &w.mods.builder
			source := saved.Source
			checkLocal := func() {
				t.Helper()
				if w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.parallel.busy() {
					t.Fatal("unexpected dispatch or lost context", w.notice)
				}
				if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 1 || string(mustRead(t, saved.Path)) != source {
					t.Fatal("unexpected registration or write", err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			mark := func(name, origin string) {
				t.Helper()
				typeText(w, name)
				if rows := w.options(); w.menu != dashboardStarterMenu || len(rows) != 1 || rows[0].label != name || !strings.Contains(rows[0].detail, origin) {
					t.Fatal("missing template", name, w.menu, w.notice)
				}
				keyboard(w, tcell.KeyTab)
				if w.menu != dashboardStarterMenu || b.history.Revision() != 0 || w.draft.text() != request {
					t.Fatal("marking opened a preview or changed Chat")
				}
			}
			mark("Git dashboard", "Built-in")
			keyboard(w, tcell.KeyCtrlU)
			mark("Desk", "Saved")
			if mode == "stale" {
				source += " "
				if err := os.WriteFile(saved.Path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
				keyboard(w, tcell.KeyCtrlU)
				typeText(w, "Git dashboard")
				w.notice = ""
			}
			keyboard(w, tcell.KeyEnter)
			checkLocal()
			if mode == "stale" {
				if w.menu != dashboardStarterMenu || w.draft.text() != request || w.notice == "" || b.history.Revision() != 0 {
					t.Fatal("expected stale hidden source rejection without partial preview", w.menu, w.notice)
				}
				if !w.reviewingMarks() || w.choice != 1 || w.options()[w.choice].label != "Desk" {
					t.Fatal("stale source hidden", w.notice)
				}
				keyboard(w, tcell.KeyTab)
				if w.notice != "" {
					t.Fatal("stale error after removal", w.notice)
				}
				keyboard(w, tcell.KeyEscape)
				if w.query.text() != "Git dashboard" || len(w.options()) != 1 || w.choice != 0 {
					t.Fatal("lost original search")
				}
				keyboard(w, tcell.KeyEnter)
				if w.menu != builderMenu || !reflect.DeepEqual(b.preview.entry.Manifest, initial) {
					t.Fatal("could not recover with remaining mark", w.notice)
				}
				checkLocal()
				return
			}
			check := func(revision uint64, want mod.Manifest) {
				t.Helper()
				if w.menu != builderMenu || b.original != nil || b.history.Revision() != revision || w.draft.text() != "" || !reflect.DeepEqual(b.preview.entry.Manifest, want) {
					t.Fatalf("expected marked templates in order at revision %d, got %d %s %s", revision, b.history.Revision(), w.menu, w.notice)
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
				t.Fatal("review changed name or tab labels")
			}
			checkLocal()
		})
	}
}
