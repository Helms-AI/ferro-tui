package studio

import (
	"os"
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestProjectBoardPickerFromChat(t *testing.T) {
	for _, mode := range []string{"open", "all", "stale"} {
		t.Run(mode, func(t *testing.T) {
			// The existing Quality dashboard has no task table.
			w, _ := offlineRevisionFixture(t, "chat")
			add := func(id, name string, tasks ...mod.TaskSnapshot) {
				t.Helper()
				board, err := mod.ProjectBoardWithTasks(name, tasks)
				if err != nil {
					t.Fatal(err)
				}
				board.ID, board.Name = id, name
				if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
					t.Fatal(err)
				}
			}
			add("api", "API", mod.TaskSnapshot{Title: "Plan tests", Status: "To do"})
			add("desk", "Desk", mod.TaskSnapshot{Title: "Review UI", Status: "In progress"}, mod.TaskSnapshot{Title: "Ship UI", Status: "Done"})
			add("archive", "Archive", mod.TaskSnapshot{Title: "Publish docs", Status: "Done"})
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 4 {
				t.Fatal("expected four dashboards", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			request, filter, id, title, status := "Show open tasks", "eSk", "desk", "Review UI", "In progress"
			want := []string{"API", "Desk"}
			scope := mod.TasksOpen
			if mode == "all" {
				request, filter, id, title, status = "Show project boards", "cHi", "archive", "Publish docs", "Done"
				want = []string{"API", "Archive", "Desk"}
				scope = ""
			}
			w.draft.set(request)
			w.attachment = "private notes"
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Project boards" || !w.localDashboardRequest(request) {
				t.Fatal("expected local project board picker", w.menu, w.notice)
			}
			var names []string
			for _, opt := range w.options() {
				names = append(names, opt.label)
			}
			slices.Sort(names)
			if !slices.Equal(names, want) {
				t.Fatal("wrong boards for scope", names)
			}
			typeText(w, filter)
			selected := w.modNamed(id)
			if rows := w.options(); selected == nil || len(rows) != 1 || rows[0].label != selected.Name {
				t.Fatal("search did not isolate the selected board")
			}
			if mode == "stale" {
				if err := os.WriteFile(selected.Path, []byte(selected.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
				w.notice = ""
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "stale" {
				if w.menu != "Project boards" || w.query.text() != filter || w.notice == "" {
					t.Fatal("stale selection lost the search or opened tasks", w.menu, w.notice)
				}
			} else {
				target := w.mods.taskTarget
				if rows := w.options(); w.menu != taskListMenu || !target.board.matches(selected) || target.scope != scope || !target.fromChat || len(rows) != 1 || rows[0].label != title || rows[0].detail != status {
					t.Fatal("expected selected board tasks in the requested scope", w.menu, w.notice)
				}
			}
			if w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.mods.builder.replies != nil || w.mods.builder.request.Prompt != "" {
				t.Fatal("picker changed Chat or dispatched work", w.menu, w.notice)
			}
		})
	}
}
