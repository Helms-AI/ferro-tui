package studio

import (
	"github.com/gdamore/tcell/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChatLayoutExport(t *testing.T) {
	for _, mode := range []string{"save", "cancel", "changed", "collision", "missing"} {
		t.Run(mode, func(t *testing.T) {
			w := newPointerTest(t, "Chat").workspace
			w.attachment = "sensitive"
			const request = "Export layout Review desk to team.json"
			if mode != "missing" {
				w.prefs.Layouts["Review desk"] = node{Pane: "panel", Title: "Review", Items: []item{{Label: "Status", Value: "Public note"}}}
			}
			w.draft.set(request)
			w.submit()
			if !w.localDashboardRequest(request) || w.confirm != nil || w.busy != "" || w.draft.text() != request {
				t.Fatal("not staged locally", w.notice)
			}
			if mode == "missing" {
				if w.menu != "" || w.notice == "" {
					t.Fatal("missing layout")
				}
				return
			}
			if w.input == nil || w.query.text() != "team.json" {
				t.Fatal(w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			path := filepath.Join(w.dir, "team.json")
			if w.confirm == nil || !strings.Contains(w.question, "\n\n{") || !strings.Contains(w.question, "Public note") || !strings.Contains(w.question, "team.json") || strings.Contains(w.question, "sensitive") {
				t.Fatal(w.question, w.notice)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("created before approval")
			}
			if mode == "changed" {
				w.prefs.Layouts["Review desk"] = node{Pane: "chat"}
			}
			if mode == "collision" {
				if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "cancel" {
				typeText(w, "n")
			} else {
				typeText(w, "y")
			}
			b, err := os.ReadFile(path)
			switch mode {
			case "save":
				if err != nil || !strings.Contains(string(b), "Public note") || strings.Contains(string(b), "sensitive") || w.draft.text() != "" {
					t.Fatal(err, w.notice)
				}
			case "collision":
				if string(b) != "original" {
					t.Fatal("replaced file")
				}
			default:
				if !os.IsNotExist(err) {
					t.Fatal("unexpected write")
				}
			}
			if w.attachment != "sensitive" || mode != "save" && w.draft.text() != request {
				t.Fatal("lost work")
			}
		})
	}
}
