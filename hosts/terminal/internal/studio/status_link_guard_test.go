package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStatusLinkGuard(t *testing.T) {
	for _, scenario := range []string{"missing", "stale", "disabled", "unavailable", "malformed"} {
		t.Run(scenario, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			t.Cleanup(w.mods.builder.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
			w.prefs.Agent = "codex"
			w.mods.entries[0].Bindings = []mod.Binding{{Provider: "codex"}}
			w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
			m, err := mod.Dashboard("Overview", []mod.Component{{Kind: "metric", Binding: "run.test"}})
			if err != nil || !w.previewDashboardTemplate(m) {
				t.Fatal(err, w.notice)
			}
			keyboard(w, tcell.KeyTab)
			instruction := "Add a link to my Status form"
			source := e.Source
			switch scenario {
			case "missing":
				delete(w.prefs.Panes, "status")
			case "stale":
				source += " "
				if err := os.WriteFile(e.Path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
			case "disabled":
				w.mods.entries[0].Disabled = true
			case "unavailable":
				w.mods.entries[0].Bindings = nil
			case "malformed":
				instruction += " and run private tests"
			}
			typeText(w, instruction)
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.menu != builderMenu || b.stage != builderChat || b.history.Revision() != 1 || b.instruction.text() != instruction || !reflect.DeepEqual(b.preview.entry.View, m.View) || len(b.turns) != 0 {
				t.Fatal("unexpected revision or lost instruction", w.menu, w.notice)
			}
			if b.request.Prompt != "" || b.replies != nil || b.cancel != nil || w.confirm != nil || w.busy != "" || w.parallel.busy() || len(w.history) != 0 || len(w.runs.latest) != 0 || w.draft.text() != "private draft" || w.attachment != "private notes" || string(mustRead(t, e.Path)) != source {
				t.Fatal("unexpected request, dispatch, file write or lost context")
			}
			if !strings.Contains(w.notice, "Status") || strings.Contains(w.notice, "private") || strings.Contains(w.notice, e.Path) || strings.Contains(w.notice, "Paused Mods") {
				t.Fatalf("expected a local Status correction, got %q", w.notice)
			}
		})
	}
}
