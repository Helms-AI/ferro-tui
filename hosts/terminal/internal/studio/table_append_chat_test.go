package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestAppendReplyTable(t *testing.T) {
	for _, mode := range []string{"single", "multi", "duplicate", "missing", "malformed"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Checkout", []mod.TaskSnapshot{{Title: "Review API", Status: "In progress"}})
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Checkout", "checkout"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			text := "Service | Owner\n--- | ---\nAPI | Core"
			request := "Add this table to Checkout as Services"
			switch mode {
			case "multi":
				text = "A | B\n--- | ---\nprivate | info\n\n" + text
			case "duplicate":
				request = "Add this table to Checkout as Tasks"
			case "missing":
				request = "Add this table to Unknown as Services"
			case "malformed":
				request = "Add this table to Checkout as"
			}
			w.history = []turn{{who: "You", body: "prompt"}, {who: "Codex", body: text}}
			w.draft.set(request)
			w.submit()
			if !w.localDashboardRequest(request) || w.confirm != nil || w.mods.builder.request.Prompt != "" {
				t.Fatal("expected local request")
			}
			if mode == "multi" {
				if w.menu != replyTablesMenu {
					t.Fatal("missing picker")
				}
				keyboard(w, tcell.KeyDown)
				keyboard(w, tcell.KeyEnter)
			}
			if mode != "single" && mode != "multi" {
				if w.menu != "" || w.notice == "" || w.draft.text() != request || !e.Current() {
					t.Fatal(w.menu, w.notice)
				}
				return
			}
			b := &w.mods.builder
			if w.menu != builderMenu || b.original == nil || b.original.Path != e.Path || !e.Current() || w.draft.text() != "" {
				t.Fatal(w.menu, w.notice)
			}
			tables, err := b.preview.entry.Manifest.DashboardTables()
			if err != nil || len(tables) != 2 || tables[0].Rows[0][1] != "In progress" || tables[1].Label != "Services" || tables[1].Rows[0][1] != "Core" {
				t.Fatal(tables, err)
			}
			keyboard(w, tcell.KeyCtrlZ)
			tables, _ = b.preview.entry.Manifest.DashboardTables()
			if len(tables) != 1 {
				t.Fatal("undo failed")
			}
			keyboard(w, tcell.KeyCtrlY)
			keyboard(w, tcell.KeyCtrlS)
			if w.confirm == nil || !e.Current() {
				t.Fatal("missing review")
			}
		})
	}
}
