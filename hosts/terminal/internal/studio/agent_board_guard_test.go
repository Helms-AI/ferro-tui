package studio

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestAgentBoardGuard(t *testing.T) {
	for _, mode := range []string{"preview", "changed source", "different pane"} {
		t.Run(mode, func(t *testing.T) {
			w := comparison(t).workspace
			t.Cleanup(w.parallel.stop)
			w.draft.set("private Chat draft")
			w.attachment, w.attachmentName = "private attachment", "private.ferro"
			w.history = []turn{{who: "You", body: "private Chat question"}, {who: "Codex", body: "- [ ] private Chat task"}}
			for i, pane := range w.layout.leaves() {
				thread := w.parallel.session(pane.Agent)
				body := "- [ ] private sibling task"
				if i == w.focus {
					body = "private introduction\n\n- [ ] Review API\n- [x] Test retries\n\nprivate closing notes"
				}
				thread.history = []turn{
					{who: "You", body: "private prior question"}, {who: agentLabel(pane.Agent), body: "- [ ] private previous task", report: &requestReport{state: requestComplete, side: true}},
					{who: "You", body: "private latest question"}, {who: agentLabel(pane.Agent), body: body, report: &requestReport{state: requestComplete, side: true}},
				}
			}
			thread := w.parallel.threads[w.active().Agent]
			keyboard(w, tcell.KeyCtrlP)
			if w.menu != "Commands" {
				t.Fatal("missing palette", w.menu)
			}
			typeText(w, "Create board from checklist")
			rows := w.options()
			if len(rows) != 1 || rows[0].label != "Create board from checklist" {
				t.Fatal("missing selected agent checklist action", w.menu, len(rows))
			}
			switch mode {
			case "preview":
				keyboard(w, tcell.KeyEnter)
			case "changed source":
				thread.history[3].body = "- [ ] private replacement"
				rows[0].choose()
			case "different pane":
				w.focus = 1 - w.focus
				rows[0].choose()
			}
			b := &w.mods.builder
			if w.draft.text() != "private Chat draft" || w.attachment != "private attachment" || w.attachmentName != "private.ferro" || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || w.parallel.busy() {
				t.Fatal("unexpected dispatch or Chat context change")
			}
			if mode != "preview" {
				if w.menu == builderMenu || b.history.Revision() != 0 {
					t.Fatal("stale palette opened preview")
				}
				return
			}
			if w.menu != builderMenu {
				t.Fatal(w.menu, w.notice)
			}
			m := b.preview.entry.Manifest
			tasks, err := m.DashboardTasks()
			if err != nil || len(tasks) != 2 || tasks[0].Title != "Review API" || tasks[0].Status != "To do" || tasks[1].Title != "Test retries" || tasks[1].Status != "Done" {
				t.Fatal("expected only selected checklist", err)
			}
			data, err := json.Marshal(m)
			if err != nil || strings.Contains(string(data), "private") {
				t.Fatal("unselected content in draft", err)
			}
		})
	}
}
