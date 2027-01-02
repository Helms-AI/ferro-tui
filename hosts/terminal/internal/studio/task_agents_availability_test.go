package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTaskAgentsAvailability(t *testing.T) {
	for _, mode := range []string{"none", "busy", "disabled", "available"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.Dashboard("Project board", []mod.Component{{Kind: "table", Label: "Tasks", Columns: []string{"Task", "Status"}, Rows: [][]string{{"Review API", "To do"}}}})
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Project board", "project-board"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			w.agents = nil
			if mode != "none" {
				entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
				if err != nil {
					t.Fatal(err)
				}
				w.receiveMods(modEvent{done: true, entries: entries})
				w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
				w.prefs.Agent = "codex"
			}
			if mode == "disabled" {
				w.prefs.Panes = map[string]paneBinding{"agent": {Disabled: true}}
			}
			const request = "Show tasks on Project board"
			w.draft.set(request)
			w.submit()
			if w.menu != taskListMenu {
				t.Fatal(w.menu, w.notice)
			}
			if mode == "busy" {
				w.parallel.threads = map[string]*agentThread{"codex": {cancel: func() { t.Error("cancelled working recipient") }}}
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != taskActionsMenu {
				t.Fatal(w.menu, w.notice)
			}
			ask, start, complete := 0, -1, -1
			for i, row := range w.options() {
				switch row.label {
				case "Ask agents":
					ask++
				case "Start task":
					start = i
				case "Complete task":
					complete = i
				}
			}
			want := 0
			if mode == "available" {
				want = 1
			}
			if ask != want || start < 0 || complete < 0 {
				t.Fatalf("got %d Ask agents rows, want %d, start=%d complete=%d", ask, want, start, complete)
			}
			if w.confirm != nil || w.draft.text() != request {
				t.Fatal("opening actions changed the draft or requested approval")
			}
			if mode == "none" || mode == "disabled" {
				w.choice = start
				keyboard(w, tcell.KeyEnter)
				if w.menu != builderMenu || !e.Current() || w.confirm != nil {
					t.Fatal(w.menu, w.notice)
				}
				task, err := w.mods.builder.preview.entry.Manifest.DashboardTask("Review API")
				if err != nil || task.Status != "In progress" {
					t.Fatal(task, err)
				}
			}
		})
	}
}
