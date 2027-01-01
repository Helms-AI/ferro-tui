package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestSavedWorkflowsGuards(t *testing.T) {
	const start = "Create a workflow called Release using saved workflows"
	for _, mode := range []string{"builtin fallback", "changed source", "duplicate alias", "missing list", "chained actions", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.TextWorkflow("Brief", []string{"Client"})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "brief-source", "Brief"
			m.Fields[0].Default = "private default"
			w, first := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			if mode != "builtin fallback" {
				other, err := mod.TextWorkflow("Status report", []string{"Notes"})
				if err != nil {
					t.Fatal(err)
				}
				other.ID, other.Name = "team-status", "Status report"
				if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
				if err != nil || len(entries) != 2 {
					t.Fatal("expected two saved workflows", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
			}
			second := w.modNamed("team-status")
			expected := ""
			if second != nil {
				expected = second.Source
			}
			request := start + " Brief and Status report"
			switch mode {
			case "changed source":
				expected += " "
				if err := os.WriteFile(second.Path, []byte(expected), 0600); err != nil {
					t.Fatal(err)
				}
			case "disabled":
				second.Disabled = true
			case "duplicate alias":
				request = start + " Brief and brief-source"
			case "missing list":
				request = start
			case "chained actions":
				request += " then publish"
			}
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.ModDirectory = t.TempDir()
			w.attachment = "private notes"
			w.draft.set(request)
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			if !w.localDashboardRequest(request) {
				t.Error("saved workflow composition could escape local routing")
			}
			b := &w.mods.builder
			if w.menu != "" || w.notice == "" || strings.Contains(w.notice, "private") || strings.Contains(w.notice, "Select an agent") || strings.Contains(w.notice, "Choose an agent") || b.history.Revision() != 0 {
				t.Error("expected local correction without preview", w.menu, w.notice)
			}
			if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || !first.Current() || second != nil && string(mustRead(t, second.Path)) != expected {
				t.Fatal("unexpected write", err)
			}
			if w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil || w.parallel.busy() {
				t.Fatal("changed draft or dispatched", w.notice)
			}
		})
	}
}
