package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"testing"
)

func TestNamedLinkStarter(t *testing.T) {
	for _, tc := range []struct{ target, value string }{
		{"saved workflow Weekly Review", "workflow:brief"},
		{"the saved dashboard Project Pulse", "dashboard:pulse"},
		{"saved workflow Missing", ""},
		{"saved dashboard Weekly Review", ""},
		{"saved workflow Weekly Review to tab Checks", ""},
	} {
		t.Run(tc.target, func(t *testing.T) {
			w, _ := workflowLookupFixture(t)
			board, err := mod.DashboardComponentExample("metric")
			if err != nil {
				t.Fatal(err)
			}
			board.ID, board.Name = "pulse", "Project Pulse"
			if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.layout, w.focus = node{Pane: "chat"}, 0
			request := "Build a dashboard with a link to " + tc.target + "."
			w.draft.set(request)
			w.submit()
			b := &w.mods.builder
			if w.busy != "" || b.request.Prompt != "" || w.attachment != "private notes" || !w.localDashboardRequest(request) {
				t.Fatal("left local request", w.notice)
			}
			if tc.value == "" {
				if w.menu != "" || w.draft.text() != request || w.notice == "" || b.history.Revision() != 0 {
					t.Fatal("lost unsupported instruction", w.menu, w.notice)
				}
				return
			}
			view := b.preview.entry.View
			if w.menu != builderMenu || len(view) != 1 || view[0].Value != tc.value || w.draft.text() != "" {
				t.Fatal("missing stable link", w.menu, w.notice)
			}
		})
	}
}
