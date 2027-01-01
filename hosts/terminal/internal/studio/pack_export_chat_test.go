package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestVersionedExportChat(t *testing.T) {
	for _, mode := range []string{"cancel", "accept", "stale", "conflict"} {
		t.Run(mode, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			request := "Export a dashboard pack for Quality to Shared views.json"
			path := filepath.Join(w.dir, "Shared views.json")
			w.attachment = "private"
			w.draft.set(request)
			w.submit()
			if w.menu != "Export dashboard pack" || w.query.text() != "Shared views.json" || w.confirm != nil {
				t.Fatal("expected editable pack path", w.menu, w.notice)
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || !strings.Contains(w.question, "pack v1") || !strings.Contains(w.question, "static text") || !strings.Contains(w.question, path) {
				t.Fatal("missing format and destination", w.question)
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
			}
			if mode == "cancel" {
				typeText(w, "n")
			} else {
				typeText(w, "y")
			}
			switch mode {
			case "accept":
				report, err := mod.CheckDashboardPack(path)
				if err != nil || report.Templates != 1 || !strings.Contains(string(mustRead(t, path)), `"pack_version"`) {
					t.Fatal(report, err)
				}
			case "conflict":
				if string(mustRead(t, path)) != "prior" || w.menu != "Export dashboard pack" {
					t.Fatal("lost existing file or format")
				}
			default:
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Fatal("unexpected write")
				}
			}
			if w.draft.text() != request || w.attachment != "private" || len(w.history) != 0 || w.busy != "" {
				t.Fatal("lost local work")
			}
		})
	}
}
