package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestCleanExitSavedDashboard(t *testing.T) {
	for _, pane := range []string{"mod", "tools", "chat"} {
		for _, key := range []tcell.Key{tcell.KeyEscape, tcell.KeyCtrlC} {
			t.Run(pane+"/"+tcell.KeyNames[key], func(t *testing.T) {
				w, e := offlineRevisionFixture(t, pane)
				w.paint(composerScreen(t, 100, 30))
				origin := w.active()
				w.attachment, w.attachmentName = "private context", "notes.md"
				if pane == "chat" {
					typeText(w, "Edit dashboard Quality")
					keyboard(w, tcell.KeyEnter)
				} else {
					w.draft.set("unsent Chat message")
					typeText(w, "/")
				}
				b := &w.mods.builder
				if w.menu != builderMenu || b.stage != builderChat || b.focus || b.original == nil || b.history.Revision() != 1 || b.instruction.text() != "" {
					t.Fatal("expected pristine saved dashboard editor", w.menu, w.notice)
				}
				if pane == "chat" {
					w.draft.set("unsent Chat message")
				}
				keyboard(w, key)
				if w.menu != "" || w.active() != origin || w.confirm != nil || b.original != nil || b.history.Revision() != 0 {
					t.Fatal("pristine editor did not return directly to original pane", w.menu, b.stage)
				}
				if w.draft.text() != "unsent Chat message" || w.attachment != "private context" || w.attachmentName != "notes.md" || !e.Current() {
					t.Fatal("lost Chat context or changed saved dashboard")
				}
			})
		}
	}
}

func TestCleanExitProtectsDashboardEdits(t *testing.T) {
	for _, state := range []string{"instruction", "edited", "undone", "redone"} {
		t.Run(state, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "mod")
			w.paint(composerScreen(t, 100, 30))
			w.draft.set("keep this draft")
			typeText(w, "/")
			const instruction = "Add Git operation"
			typeText(w, instruction)
			b := &w.mods.builder
			if state != "instruction" {
				keyboard(w, tcell.KeyEnter)
				if b.history.Revision() != 2 {
					t.Fatal("missing local edit", w.notice)
				}
			}
			if state == "undone" || state == "redone" {
				keyboard(w, tcell.KeyCtrlZ)
			}
			if state == "redone" {
				keyboard(w, tcell.KeyCtrlY)
			}
			keyboard(w, tcell.KeyEscape)
			if w.menu != builderMenu || b.stage != builderDiscard || !e.Current() {
				t.Fatal("unreviewed work discarded", w.menu, b.stage)
			}
			keyboard(w, tcell.KeyEscape)
			if b.stage != builderChat || w.draft.text() != "keep this draft" {
				t.Fatal("lost editing context")
			}
			if state == "instruction" {
				if b.instruction.text() != instruction {
					t.Fatal("lost unsent instruction")
				}
				return
			}
			if state == "undone" {
				keyboard(w, tcell.KeyCtrlY)
			}
			if len(b.preview.entry.View) != 2 || b.preview.entry.View[1].Binding != "git.operation" {
				t.Fatal("lost edit or redo")
			}
			keyboard(w, tcell.KeyCtrlZ)
			if len(b.preview.entry.View) != 1 || !e.Current() {
				t.Fatal("lost undo or changed original")
			}
		})
	}
}
