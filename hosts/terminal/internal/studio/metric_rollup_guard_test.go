package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"os"
	"strings"
	"testing"
)

func TestMetricRollupGuards(t *testing.T) {
	for _, mode := range []string{"queue", "stale", "empty", "ok"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.DashboardComponentExample("metric")
			if mode == "empty" {
				m, err = mod.Dashboard("Empty", []mod.Component{{Kind: "metrics", Value: "dashboard:other"}})
			}
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Daily", "daily"
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			if mode == "queue" {
				w.chat.queue = []followUp{{}}
			}
			if mode == "stale" {
				if err := os.WriteFile(saved.Path, []byte(saved.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			text := "Create a dashboard with live metrics from dashboard Daily"
			w.draft.set(text)
			if !w.modChat(text) || !w.localDashboardRequest(text) || w.busy != "" || w.mods.builder.request.Prompt != "" {
				t.Fatal("not handled locally", w.notice)
			}
			b := &w.mods.builder
			if mode == "ok" {
				if b.history.Revision() != 1 || w.menu != builderMenu || len(b.preview.entry.View) != 1 || b.preview.entry.View[0].Value != "dashboard:daily" {
					t.Fatal("expected single source", w.notice)
				}
				return
			}
			hint := map[string]string{"empty": "own metrics", "queue": "pending requests", "stale": revisionChanged}[mode]
			if b.history.Revision() != 0 || w.draft.text() != text || !strings.Contains(w.notice, hint) {
				t.Fatal("lost correction", mode, w.notice)
			}
		})
	}
}
