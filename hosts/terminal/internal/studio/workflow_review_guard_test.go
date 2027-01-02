package studio

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowReviewGuards(t *testing.T) {
	for _, mode := range []string{"changed source", "edited answer", "absent", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.PromptWorkflow("Release")
			if err != nil {
				t.Fatal(err)
			}
			if mode != "absent" {
				if err := json.Unmarshal([]byte(`{"review_question":"Which checks remain?"}`), &m); err != nil {
					t.Fatal(err)
				}
			}
			m.ID, m.Name = "brief", "Brief"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.parallel.stop)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
			w.prefs.Agent = "codex"
			w.openMod(e.ID)
			typeText(w, "Ship")
			keyboard(w, tcell.KeyEnter)
			if _, err := w.workflowQuestionSource(e.ID); err != nil {
				t.Fatal(err)
			}
			if mode == "disabled" {
				w.prefs.Panes = map[string]paneBinding{"agent": {Disabled: true}}
			}
			keyboard(w, tcell.KeyCtrlP)
			typeText(w, "Review workflow question")
			rows := w.options()
			if mode == "absent" || mode == "disabled" {
				if len(rows) != 0 {
					t.Fatal("unexpected review action")
				}
				return
			}
			if len(rows) != 1 {
				t.Fatal("missing review action")
			}
			if mode == "changed source" {
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				w.mods.forms[e.ID].fields["target"].set("Updated")
			}
			rows[0].choose()
			if w.menu != "Commands" || w.notice == "" || w.parallel.form.source != nil || w.confirm != nil || w.parallel.busy() {
				t.Fatal("stale review opened", w.menu, w.notice)
			}
		})
	}
}
