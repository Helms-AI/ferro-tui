package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestThemePreviewGuards(t *testing.T) {
	for _, mode := range []string{"cancel", "save failure", "Preview theme Unknown", "Preview theme Paper and save"} {
		t.Run(mode, func(t *testing.T) {
			w := fixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.Agent = "offline"
			w.prefs.Theme = "ferro"
			draft := "Unsent chat question"
			w.attachment, w.attachmentName = "private attachment", "notes.txt"
			if strings.HasPrefix(mode, "Preview theme") {
				draft = mode
				w.draft.set(draft)
				w.notice = ""
				w.submit()
				if w.menu != "" || !strings.Contains(strings.ToLower(w.notice), "theme") {
					t.Errorf("expected local theme correction, got %q %q", w.menu, w.notice)
				}
			} else {
				w.draft.set(draft)
				w.config = filepath.Join(t.TempDir(), "file")
				if err := os.WriteFile(w.config, []byte("keep"), 0600); err != nil {
					t.Fatal(err)
				}
				keyboard(w, tcell.KeyCtrlP)
				typeText(w, "Preview theme")
				if rows := w.options(); len(rows) != 1 || rows[0].label != "Preview theme" {
					t.Fatal("missing Preview theme command")
				}
				keyboard(w, tcell.KeyEnter)
				if w.menu == "" || w.menu == "Commands" || len(w.options()) < 2 {
					t.Fatal("missing palette picker", w.menu)
				}
				keyboard(w, tcell.KeyDown)
				if w.draft.text() != draft || w.attachment != "private attachment" {
					t.Fatal("browsing themes changed Chat")
				}
				if mode == "cancel" {
					keyboard(w, tcell.KeyEscape)
				} else {
					w.notice = ""
					keyboard(w, tcell.KeyEnter)
					if !strings.Contains(strings.ToLower(w.notice), "save") {
						t.Error("missing theme save error", w.notice)
					}
				}
				if data, err := os.ReadFile(w.config); err != nil || string(data) != "keep" {
					t.Fatal("unexpected config change", err)
				}
			}
			if w.prefs.Theme != "ferro" || w.draft.text() != draft || w.attachment != "private attachment" || w.attachmentName != "notes.txt" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("changed theme, lost Chat state or dispatched work", w.notice)
			}
		})
	}
}
