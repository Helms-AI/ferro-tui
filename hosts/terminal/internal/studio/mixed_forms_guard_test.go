package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestMixedFormsGuards(t *testing.T) {
	for _, mode := range []string{"stale source", "duplicate field ID"} {
		t.Run(mode, func(t *testing.T) {
			field := "Owner"
			if mode == "duplicate field ID" {
				field = "Name"
			}
			saved, err := mod.TextWorkflow("Release gate", []string{field})
			if err != nil {
				t.Fatal(err)
			}
			saved.ID, saved.Name = "gate", "Release gate"
			saved.Fields[0].Default = "private default"
			w, e := withMod(t, saved, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.prefs.ModDirectory = t.TempDir()
			w.layout, w.focus = node{Pane: "chat"}, 0
			const request = "Create a workflow called Daily from a template"
			w.draft.set(request)
			w.attachment = "private notes"
			keyboard(w, tcell.KeyEnter)
			for _, name := range []string{"Greeting", "Release gate"} {
				typeText(w, name)
				if rows := w.options(); w.menu != starterMenu || len(rows) != 1 || rows[0].label != name {
					t.Fatal("missing workflow starter", name, w.menu, w.notice)
				}
				keyboard(w, tcell.KeyTab)
				keyboard(w, tcell.KeyCtrlU)
			}
			typeText(w, "Greeting")
			if len(w.options()) != 1 || len(w.mods.launcher.marked) != 2 {
				t.Fatal("expected two marked workflows across filters")
			}
			expected := e.Source
			if mode == "stale source" {
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			rows := w.options()
			if !w.reviewingMarks() || len(rows) != 2 || w.choice != 1 || !strings.Contains(rows[1].label, e.Name) || w.notice == "" || strings.Contains(w.notice, "private") || b.history.Revision() != 0 || w.draft.text() != request {
				t.Fatal("missing focused correction for hidden second workflow", w.menu, w.choice, w.notice)
			}
			keyboard(w, tcell.KeyTab)
			if rows := w.options(); len(rows) != 1 || !strings.Contains(rows[0].label, "Greeting") || len(w.mods.launcher.marked) != 1 {
				t.Fatal("did not remove the conflicting workflow")
			}
			keyboard(w, tcell.KeyEnter)
			want, err := mod.StarterDraft("Greeting", "Daily")
			if err != nil || w.menu != builderMenu || b.history.Revision() != 1 || b.original != nil || !reflect.DeepEqual(b.preview.entry.Manifest, want) || w.draft.text() != "" {
				t.Fatal("expected only the remaining starter", err, w.menu, w.notice)
			}
			files, err := os.ReadDir(w.prefs.ModDirectory)
			if err != nil || len(files) != 0 || string(mustRead(t, e.Path)) != expected || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("recovery wrote, lost context or dispatched", err, w.notice)
			}
		})
	}
}

func TestMissingWorkflowSingleStarter(t *testing.T) {
	m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:release-gate"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "desk", "Desk"
	w, owner := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.agents = nil
	w.prefs.Agent = "offline"
	w.layout, w.focus = node{Pane: "chat"}, 0
	const request = "Create missing workflow release-gate for dashboard Desk"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Greeting")
	keyboard(w, tcell.KeyTab)
	if w.menu != starterMenu || w.markingLibrary() || len(w.mods.launcher.marked) != 0 {
		t.Fatal("dependency repair must only allow one starter")
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.history.Revision() != 1 || b.preview.entry.Title != "release-gate" || w.draft.text() != request || !owner.Current() || w.busy != "" || w.confirm != nil || b.request.Prompt != "" {
		t.Fatal("lost single starter repair", w.menu, w.notice)
	}
}
