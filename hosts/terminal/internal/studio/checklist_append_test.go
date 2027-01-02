package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
	"os"
	"testing"
)

func TestAppendChatChecklist(t *testing.T) {
	for _, mode := range []string{"append", "stale", "duplicate", "missing", "unfinished", "busy"} {
		t.Run(mode, func(t *testing.T) {
			m, err := mod.ProjectBoardWithTasks("Checkout", []mod.TaskSnapshot{{Title: "Review API", Status: "In progress"}})
			if err != nil {
				t.Fatal(err)
			}
			m.Name, m.ID = "Checkout", "checkout"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			w.history = []turn{{who: "You", body: "plan"}, {who: "Codex", body: "- [x] Write tests\n- [ ] Confirm fix"}}
			request := "Add this checklist to Checkout"
			switch mode {
			case "stale":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "duplicate":
				w.history[1].body += "\n- [x] Review API"
			case "missing":
				request = "Add this checklist to Missing"
			case "unfinished":
				w.history[1].incomplete = true
			case "busy":
				w.busy = "testing"
			}
			w.draft.set(request)
			w.submit()
			if !w.localDashboardRequest(request) || w.confirm != nil || w.mods.builder.request.Prompt != "" {
				t.Fatal("not isolated")
			}
			if mode != "append" {
				if w.menu != "" || w.notice == "" || w.draft.text() != request {
					t.Fatal("expected local correction", w.menu, w.notice)
				}
				return
			}
			b := &w.mods.builder
			if w.menu != builderMenu || b.original == nil || b.original.Path != e.Path || w.draft.text() != "" || !e.Current() {
				t.Fatal(w.menu, w.notice)
			}
			tasks, err := b.preview.entry.Manifest.DashboardTasks()
			if err != nil || len(tasks) != 3 || tasks[0].Status != "In progress" || tasks[1].Status != "Done" || tasks[2].Title != "Confirm fix" {
				t.Fatal(tasks, err)
			}
			keyboard(w, tcell.KeyCtrlZ)
			tasks, _ = b.preview.entry.Manifest.DashboardTasks()
			if len(tasks) != 1 || !e.Current() {
				t.Fatal("non-atomic undo")
			}
			keyboard(w, tcell.KeyCtrlY)
			keyboard(w, tcell.KeyCtrlS)
			if w.confirm == nil || !e.Current() {
				t.Fatal("missing save approval", w.notice)
			}
		})
	}
}
