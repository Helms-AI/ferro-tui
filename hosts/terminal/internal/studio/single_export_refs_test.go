package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestSingleDashboardExportReferences(t *testing.T) {
	for _, request := range []string{"Export dashboard Notes to desk.json", "Export a dashboard pack for Notes to desk.json"} {
		t.Run(request, func(t *testing.T) {
			m, err := mod.Dashboard("Notes", []mod.Component{{Kind: "navigate", Value: "dashboard:site"}, {Kind: "navigate", Value: "workflow:check"}, {Kind: "navigate", Value: "layouts.saved"}, {Kind: "navigate", Value: "dashboard:site"}, {Kind: "text", Value: "private body"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "notes", "Notes"
			w, _ := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.draft.set(request)
			w.submit()
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || strings.Count(w.question, "dashboard:site") != 1 || strings.Count(w.question, "workflow:check") != 1 || strings.Contains(w.question, "layouts.saved") || strings.Contains(w.question, "private body") || !strings.Contains(w.question, "registrations are not included") {
				t.Fatal("missing local dependency review", w.question, w.notice)
			}
		})
	}
}
