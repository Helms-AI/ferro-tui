package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatLayoutImport(t *testing.T) {
	for _, mode := range []string{"save", "cancel", "changed", "exists", "broken", "late collision"} {
		t.Run(mode, func(t *testing.T) {
			w := newPointerTest(t, "Chat").workspace
			w.attachment = "unrelated"
			before := w.name
			const name = "Morning Review"
			const prompt = "Import layout team.json as " + name
			path := filepath.Join(w.dir, "team.json")
			data, err := encodeLayoutDocument("Chat", node{Pane: "output"})
			if err != nil {
				t.Fatal(err)
			}
			if mode == "broken" {
				data = []byte("private untrusted content")
			}
			write := func(raw []byte) {
				if err := os.WriteFile(path, raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			write(data)
			if mode == "exists" {
				w.prefs.Layouts[name] = node{Pane: "chat"}
			}
			w.draft.set(prompt)
			w.submit()
			if !w.localDashboardRequest(prompt) || w.menu != "Import layout" || w.query.text() != "team.json" || w.confirm != nil {
				t.Fatal("missing local path", w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "broken" || mode == "exists" {
				if w.confirm != nil || w.notice == "" || strings.Contains(w.notice, "private") || w.draft.text() != prompt {
					t.Fatal("unexpected preview", w.notice)
				}
				return
			}
			if w.confirm == nil || !strings.Contains(w.question, name) || !strings.Contains(w.question, "output") || strings.Contains(w.question, "unrelated") {
				t.Fatal("missing review", w.question, w.notice)
			}
			if mode == "changed" {
				write(append(data, ' '))
			}
			if mode == "late collision" {
				w.prefs.Layouts[name] = node{Pane: "chat"}
			}
			if mode == "cancel" {
				typeText(w, "n")
			} else {
				typeText(w, "y")
			}
			if w.name != before || w.attachment != "unrelated" || w.busy != "" {
				t.Fatal("changed workspace")
			}
			if mode == "save" {
				p, err := loadSettings(w.config)
				if err != nil || p.Layouts[name].Pane != "output" || w.draft.text() != "" {
					t.Fatal("not persisted", w.notice, err)
				}
			} else if w.prefs.Layouts[name].Pane == "output" || w.draft.text() != prompt {
				t.Fatal("unexpected write or lost request")
			}
		})
	}
}
