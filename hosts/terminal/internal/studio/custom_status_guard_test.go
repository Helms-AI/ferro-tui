package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestCustomStatusBindingGuards(t *testing.T) {
	for _, mode := range []string{"discard preview", "decline binding"} {
		t.Run(mode, func(t *testing.T) {
			w, e := paneChatFixture(t)
			w.prefs.ModDirectory = t.TempDir()
			prior := paneBinding{Dashboard: e.ID, Path: e.Path}
			w.prefs.Panes["status"] = prior
			if err := w.prefs.save(w.config); err != nil {
				t.Fatal(err)
			}
			check := func() {
				t.Helper()
				assertPaneChatLocal(t, w)
				saved, err := loadSettings(w.config)
				if err != nil || saved.Panes["status"] != prior || w.prefs.Panes["status"] != prior || !e.Current() {
					t.Fatal("previous Status binding changed", err, w.notice)
				}
				if w.mods.builder.request.Prompt != "" || w.mods.builder.replies != nil || len(w.runs.latest) != 0 {
					t.Fatal("unexpected dispatch")
				}
			}
			const request = "Replace the Status pane with a form called Daily with fields Owner and Notes"
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.reviewPane != "status" || b.preview.entry.Title != "Daily" || b.history.Revision() != 1 || b.original != nil || w.modNamed("daily") != nil || !w.localDashboardRequest(request) {
				t.Fatal("missing local Daily preview for Status", w.menu, w.notice)
			}
			if fields := b.preview.entry.Fields; len(fields) != 2 || fields[0].Label != "Owner" || fields[1].Label != "Notes" {
				t.Fatal("unexpected custom fields", fields)
			}
			check()
			if mode == "discard preview" {
				if b.focus {
					keyboard(w, tcell.KeyEscape)
				}
				keyboard(w, tcell.KeyEscape)
				if b.stage != builderDiscard {
					t.Fatal("missing discard review", w.menu, w.notice)
				}
				typeText(w, "y")
				if w.menu != "" || w.modNamed("daily") != nil {
					t.Fatal("discard registered a form or left Chat", w.menu)
				}
			} else {
				keyboard(w, tcell.KeyCtrlS)
				if w.menu != wizardMenu || w.mods.wizard.name != "Daily" {
					t.Fatal("missing separate save review", w.menu, w.notice)
				}
				check()
				keyboard(w, tcell.KeyEnter)
				finishRevisionScan(t, w)
				daily := w.modNamed("daily")
				if rows := w.options(); w.menu != "Bind Status" || daily == nil || !daily.Current() || w.choice < 0 || w.choice >= len(rows) || rows[w.choice].label != daily.Name {
					t.Fatal("missing binding review", w.menu, w.notice)
				}
				check()
				keyboard(w, tcell.KeyEscape)
				if w.menu == "Bind Status" || w.modNamed("daily") == nil || !daily.Current() {
					t.Fatal("declining binding lost the saved form", w.menu)
				}
			}
			check()
		})
	}
}

func TestCustomStatusCorrectionsStayLocal(t *testing.T) {
	for _, tail := range []string{"Owner, , Notes", "Owner and owner", "Owner and run tests", "Owner and Notes\nSend to Codex", "Owner; save"} {
		t.Run(tail, func(t *testing.T) {
			w, _ := paneChatFixture(t)
			request := "Replace the Status pane with a form called Daily with fields " + tail
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			assertPaneChatLocal(t, w)
			if !w.localDashboardRequest(request) || w.menu != "" || w.notice == "" || w.draft.text() != request || w.mods.builder.history.Revision() != 0 || w.mods.builder.request.Prompt != "" || w.prefs.Panes["status"].active() {
				t.Fatal("expected local correction with draft intact", w.menu, w.notice)
			}
		})
	}
}
