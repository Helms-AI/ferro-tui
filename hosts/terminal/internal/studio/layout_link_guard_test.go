package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestLayoutLinkGuards(t *testing.T) {
	for _, mode := range []string{"stale", "cancel picker", "decline discard"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Workspaces", []mod.Component{{Kind: "navigate", Value: "layouts.saved"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "workspaces", "Workspaces"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.name, w.layoutEdited = "", true
			w.prefs.Layouts["Morning Review"] = node{Pane: "tools"}
			w.draft.set("private draft")
			w.attachment, w.attachmentName = "private notes", "notes.txt"
			w.paint(composerScreen(t, 120, 36))
			original, focus := w.layout.clone(), w.focus
			if mode == "stale" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			if mode == "stale" {
				if w.menu != "" || w.notice == "" {
					t.Fatal("stale link was not rejected", w.menu, w.notice)
				}
			} else {
				if w.menu != savedLayoutsMenu || w.confirm != nil {
					t.Fatal("expected saved layouts picker", w.menu, w.notice)
				}
				typeText(w, "Morning Review")
				if rows := w.options(); len(rows) != 1 || rows[0].label != "Morning Review" {
					t.Fatal("missing saved layout")
				}
				if mode == "decline discard" {
					keyboard(w, tcell.KeyEnter)
					if w.confirm == nil || !strings.Contains(w.question, "unsaved layout") {
						t.Fatal("missing unsaved layout warning", w.question)
					}
					typeText(w, "n")
				}
				if w.menu == savedLayoutsMenu {
					keyboard(w, tcell.KeyEsc)
				}
			}
			if w.menu != "" || w.name != "" || !w.layoutEdited || w.focus != focus || !reflect.DeepEqual(w.layout.clone(), original) {
				t.Fatal("changed unsaved layout", w.menu, w.notice)
			}
			if w.draft.text() != "private draft" || w.attachment != "private notes" || w.attachmentName != "notes.txt" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 {
				t.Fatal("consumed Chat or dispatched work")
			}
		})
	}
}
