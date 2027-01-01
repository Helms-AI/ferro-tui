package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowDetailsGuards(t *testing.T) {
	for _, mode := range []string{"before Tab", "before Enter"} {
		t.Run(mode, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			const request = "Show my saved workflows"
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			typeText(w, "brief")
			if rows := w.options(); w.menu != workflowLibrary || len(rows) != 1 || !strings.Contains(rows[0].label, e.Name) {
				t.Fatal("missing filtered saved workflow", w.menu, w.notice)
			}
			key := tcell.KeyTab
			if mode == "before Enter" {
				keyboard(w, tcell.KeyTab)
				if w.menu != "Workflow details" {
					t.Fatal("missing details", w.menu, w.notice)
				}
				key = tcell.KeyEnter
			}
			changed := strings.Replace(e.Source, e.Name, "Replacement workflow", 1)
			if changed == e.Source {
				t.Fatal("fixture missing workflow name")
			}
			if err := os.WriteFile(e.Path, []byte(changed), 0600); err != nil {
				t.Fatal(err)
			}
			w.notice = ""
			keyboard(w, key)
			if w.notice == "" || w.menu == "" || mode == "before Tab" && w.menu != workflowLibrary || w.active().Mod != "" {
				t.Fatal("stale workflow did not block inspection or opening", w.menu, w.notice)
			}
			screen := composerScreen(t, 110, 32)
			w.paint(screen)
			text := screenText(screen)
			if strings.Contains(text, "Replacement workflow") || strings.Contains(text, "private instructions") {
				t.Fatal("exposed changed or private content")
			}
			if w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || w.parallel.busy() || len(w.history) != 0 || len(w.runs.latest) != 0 || string(mustRead(t, e.Path)) != changed {
				t.Fatal("stale workflow changed Chat, dispatched work or rewrote source", w.notice)
			}
		})
	}
}
