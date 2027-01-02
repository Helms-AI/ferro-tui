package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestAgentMenuFromMonitor(t *testing.T) {
	for _, offline := range []bool{false, true} {
		m, err := mod.Dashboard("Monitor", []mod.Component{{Kind: "navigate", Value: "agents.menu"}})
		if err != nil {
			t.Fatal(err)
		}
		m.Name, m.ID = "Monitor", "monitor"
		w, _ := withMod(t, m, nil)
		t.Cleanup(w.mods.stop)
		if !offline {
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
		}
		w.draft.set("preserve draft")
		screen := composerScreen(t, 100, 26)
		w.paint(screen)
		keyboard(w, tcell.KeyEnter)
		if offline {
			if w.menu != "" || !strings.Contains(w.notice, "No installed agents") {
				t.Fatal("missing offline guidance", w.notice)
			}
		} else {
			if w.menu != "Agents" {
				t.Fatal("did not open Agents", w.menu, w.notice)
			}
			w.paint(screen)
			if !strings.Contains(screenText(screen), "Codex") {
				t.Fatal("provider missing")
			}
		}
		if w.draft.text() != "preserve draft" || w.busy != "" || w.confirm != nil || w.parallel.busy() || len(w.runs.latest) != 0 {
			t.Fatal("link did more than open the menu")
		}
	}
}
