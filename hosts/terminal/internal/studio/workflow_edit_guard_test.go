package studio

import (
	"os"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowEditGuards(t *testing.T) {
	for _, mode := range []string{"stage only", "stale", "unregistered", "ambiguous", "colon name", "literal name", "missing"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.TextWorkflow("Daily", []string{"Owner", "Notes"})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "brief", "Daily"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.agents = nil
			w.prefs.Agent = "offline"
			w.attachment = "private notes"
			const instruction = "Keep as Another"
			request := "Edit workflow Daily: " + instruction
			expected := e.Source
			target, staged := "", instruction
			switch mode {
			case "stage only":
				target = e.ID
			case "stale":
				expected += " "
				if err := os.WriteFile(e.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			case "unregistered":
				if err := w.modCatalog().Unregister(e.Path); err != nil {
					t.Fatal(err)
				}
			case "missing":
				request = "Edit workflow Missing: Add a field called Owner"
			case "ambiguous", "colon name", "literal name":
				other := m
				other.ID, other.Name = "second", "DAILY"
				if mode == "colon name" {
					other.Name = "Daily: Team"
					request = "Edit workflow Daily: Team: " + instruction
					target = other.ID
				} else if mode == "literal name" {
					other.Name = "Daily: " + instruction
					target, staged = other.ID, ""
				}
				if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil || len(entries) != 2 {
					t.Fatal("expected two workflows", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
			}
			w.notice = ""
			w.draft.set(request)
			if !w.localDashboardRequest(request) {
				t.Error("explicit workflow edit could escape follow-up editor")
			}
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if w.attachment != "private notes" || len(w.history) != 0 || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil || w.modNamed("another") != nil || string(mustRead(t, e.Path)) != expected {
				t.Fatal("workflow edit dispatched work, changed registration or lost attachment", w.notice)
			}
			if second := w.modNamed("second"); second != nil && !second.Current() {
				t.Fatal("changed second workflow")
			}
			if target == "" {
				if w.menu != "" || w.draft.text() != request || w.notice == "" || b.history.Revision() != 0 {
					t.Fatal("unsafe target must preserve the Chat draft", w.menu, w.notice)
				}
				return
			}
			if w.menu != builderMenu || b.stage != builderChat || b.original == nil || b.original.ID != target || b.history.Revision() != 1 || b.instruction.text() != staged {
				t.Fatal("expected only a staged instruction for the selected workflow", w.menu, b.instruction.text(), w.notice)
			}
		})
	}
}
