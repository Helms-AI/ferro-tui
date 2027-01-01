package studio

import (
	"strings"
	"testing"
)

func TestStartWithBoundStatusLink(t *testing.T) {
	for _, mode := range []string{"current", "missing", "compound", "tab"} {
		t.Run(mode, func(t *testing.T) {
			w, e, _ := statusInputFixture(t)
			t.Cleanup(w.mods.stop)
			w.layout = node{Pane: "chat"}
			request := "Build a dashboard with a link to my Status form"
			if mode == "missing" {
				delete(w.prefs.Panes, "status")
			}
			if mode == "tab" {
				request += " to tab Checks"
			}
			if mode == "compound" {
				request += " and run tests"
			}
			w.draft.set(request)
			w.submit()
			b := &w.mods.builder
			if !w.localDashboardRequest(request) || w.busy != "" || w.attachment != "private" || len(w.runs.latest) != 0 || w.confirm != nil || b.request.Prompt != "" || b.stage != builderChat {
				t.Fatal("request escaped local handling", w.menu, w.notice)
			}
			if mode != "current" {
				if b.history.Revision() != 0 || w.draft.text() != request || !strings.Contains(w.notice, "Status") {
					t.Fatal("missing recovery", w.notice)
				}
				return
			}
			if w.menu != builderMenu || len(b.preview.entry.View) != 1 || b.preview.entry.View[0].Value != "workflow:"+e.ID {
				t.Fatal("missing fixed Status link", w.menu, w.notice)
			}
			delete(w.prefs.Panes, "status")
			m, _ := b.history.Current()
			if m.View[0].Value != "workflow:"+e.ID {
				t.Fatal("link followed binding")
			}
		})
	}
}
