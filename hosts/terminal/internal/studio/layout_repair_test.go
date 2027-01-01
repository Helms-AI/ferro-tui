package studio

import (
	"github.com/gdamore/tcell/v2"
	"os"
	"strings"
	"testing"
)

func TestChatLayoutRepair(t *testing.T) {
	for _, mode := range []string{"save", "cancel", "changed source", "changed mod", "collision"} {
		t.Run(mode, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			keyboard(w, tcell.KeyF2)
			const source = "Agent room"
			const target = "Agent room copy"
			w.prefs.Layouts[source] = node{Split: "row", Ratio: 60, A: &node{Pane: "mod", Mod: "missing"}, B: &node{Pane: "agent", Agent: "claude"}}
			before := w.name
			const prompt = "Repair layout Agent room: Replace Mod missing with brief"
			w.draft.set(prompt)
			w.submit()
			if !w.localDashboardRequest(prompt) || w.query.text() != target || w.input == nil || w.confirm != nil {
				t.Fatal("expected copy name", w.notice, w.menu)
			}
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || !strings.Contains(w.question, target) || !strings.Contains(w.question, "missing → brief") || !strings.Contains(w.question, "Claude Code") || strings.Contains(w.question, "private") {
				t.Fatal(w.question, w.notice)
			}
			switch mode {
			case "changed source":
				w.prefs.Layouts[source].B.Agent = "codex"
			case "changed mod":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "collision":
				w.prefs.Layouts[target] = node{Pane: "output"}
			}
			if mode == "cancel" {
				typeText(w, "n")
			} else {
				typeText(w, "y")
			}
			if w.name != before || w.prefs.Layouts[source].A.Mod != "missing" || w.attachment != "private notes" {
				t.Fatal("changed source")
			}
			if mode == "save" {
				p, err := loadSettings(w.config)
				if err != nil || p.Layouts[target].A == nil || p.Layouts[target].A.Mod != "brief" || w.draft.text() != "" {
					t.Fatal("no repaired copy", err, w.notice)
				}
			} else if w.prefs.Layouts[target].A != nil || w.draft.text() != prompt {
				t.Fatal("wrote or lost draft")
			}
		})
	}
}
