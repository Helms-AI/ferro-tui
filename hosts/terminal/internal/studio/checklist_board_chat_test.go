package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestChecklistBoardChat(t *testing.T) {
	const reply = "Private notes\n\n- [x] Review API\n- [ ] Test retries\n\nPrivate footer"
	for _, mode := range []string{"named", "default", "failed", "empty", "malformed", "duplicate", "busy"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.history = []turn{{who: "You", body: "private prompt"}, {who: "Codex", body: reply}}
			request := "Turn this checklist into a project board called Checkout"
			title := "Checkout"
			switch mode {
			case "default":
				request = "Turn the last checklist into a project board"
				title = "Project board"
			case "failed":
				w.history[1].report = &requestReport{state: requestFailed}
			case "empty":
				w.history = nil
			case "malformed":
				request += " and run tests"
			case "duplicate":
				w.history[1].body = strings.Replace(reply, "Test retries", "Review API", 1)
			case "busy":
				w.busy = "test"
			}
			w.draft.set(request)
			w.attachment = "private notes"
			w.submit()
			if !w.localDashboardRequest(request) || w.confirm != nil || w.mods.builder.request.Prompt != "" || w.attachment != "private notes" || len(w.runs.latest) != 0 {
				t.Fatal("not isolated")
			}
			if mode != "named" && mode != "default" {
				if w.draft.text() != request || w.menu != "" || w.notice == "" {
					t.Fatal("failed guard", w.menu, w.notice)
				}
				return
			}
			b := w.mods.builder.preview.entry
			if w.menu != builderMenu || w.draft.text() != "" || b.Title != title {
				t.Fatal(w.menu, w.notice)
			}
			tasks, err := b.Manifest.DashboardTasks()
			if err != nil || len(tasks) != 2 || tasks[0].Title != "Review API" || tasks[0].Status != "Done" || tasks[1].Title != "Test retries" || tasks[1].Status != "To do" {
				t.Fatal(tasks, err)
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || w.modNamed(modID(title)) != nil {
				t.Fatal("expected save review")
			}
		})
	}
}
