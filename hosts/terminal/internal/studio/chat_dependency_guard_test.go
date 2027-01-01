package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestChatDependencyGuards(t *testing.T) {
	for _, tc := range []struct{ name, request string }{
		{"wrong kind", "Create missing dashboard release-gate for dashboard Desk"},
		{"unreferenced", "Create missing workflow other-gate for dashboard Desk"},
		{"chained", "Create missing workflow release-gate for dashboard Desk then publish"},
		{"unknown owner", "Create missing workflow release-gate for dashboard Unknown"},
		{"available", "Create missing workflow release-gate for dashboard Desk"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := mod.Dashboard("Desk", []mod.Component{{Kind: "navigate", Value: "workflow:release-gate"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "desk", "Desk"
			w, owner := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.ModDirectory = t.TempDir()
			if tc.name == "available" {
				target, err := mod.TextWorkflow("Release gate", []string{"Owner"})
				if err != nil {
					t.Fatal(err)
				}
				target.ID, target.Name = "release-gate", "Release gate"
				if err := w.modCatalog().Create(t.TempDir(), target); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil || len(entries) != 2 {
					t.Fatal("missing target or board", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
				if target, _ := w.resolveLink(linkedMod{id: "release-gate"}); target == nil {
					t.Fatal("fixture needs a usable workflow")
				}
			}
			w.draft.set(tc.request)
			w.attachment = "private notes"
			w.notice = ""
			if !w.localDashboardRequest(tc.request) {
				t.Error("dependency creation could escape local follow-up routing")
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != "" || w.notice == "" || strings.Contains(w.notice, "Select an agent") || strings.Contains(w.notice, "Choose an agent") {
				t.Error("expected local correction without a picker", w.menu, w.notice)
			}
			b := &w.mods.builder
			files, err := os.ReadDir(w.prefs.ModDirectory)
			if err != nil || len(files) != 0 || !owner.Current() || w.draft.text() != tc.request || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.history.Revision() != 0 || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("invalid request wrote, consumed Chat or dispatched work", err, w.notice)
			}
		})
	}
}
