package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReviewWorkflowExport(t *testing.T) {
	for _, mode := range []string{"cancel", "accept", "stale", "conflict", "pending"} {
		t.Run(mode, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			const request = "Export workflow Weekly Review to Team file.json"
			path := filepath.Join(w.dir, "Team file.json")
			w.draft.set(request)
			w.submit()
			if w.menu != "Export workflow template" || !w.localDashboardRequest(request) || w.query.text() != "Team file.json" || w.confirm != nil {
				t.Fatal("expected editable destination", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || !strings.Contains(w.question, path) || !strings.Contains(w.question, "instructions") || !strings.Contains(w.question, "defaults") || strings.Contains(w.question, "private instructions") {
				t.Fatal("missing disclosure", w.question)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("premature write")
			}
			switch mode {
			case "stale":
				if err := os.WriteFile(e.Path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			case "conflict":
				if err := os.WriteFile(path, []byte("prior"), 0600); err != nil {
					t.Fatal(err)
				}
			case "pending":
				w.busy = "pending"
			}
			if mode == "cancel" {
				typeText(w, "n")
			} else {
				typeText(w, "y")
			}
			switch mode {
			case "accept":
				m, err := mod.LoadWorkflowTemplate(path)
				if err != nil || m.Template != e.Template || m.ID != "preview" {
					t.Fatal("round trip failed", err, w.notice)
				}
			case "conflict":
				if string(mustRead(t, path)) != "prior" || w.menu != "Export workflow template" {
					t.Fatal("lost prior file or retry")
				}
			default:
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("unexpected write")
				}
			}
			if w.draft.text() != request || w.attachment != "private notes" || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("lost draft or dispatched")
			}
		})
	}
}
