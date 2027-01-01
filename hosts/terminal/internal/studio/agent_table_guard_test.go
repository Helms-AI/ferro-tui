package studio

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestAgentTablePickerGuard(t *testing.T) {
	for _, mode := range []string{"preview", "different agent", "changed reply", "new side draft"} {
		t.Run(mode, func(t *testing.T) {
			w := comparison(t).workspace
			t.Cleanup(w.parallel.stop)
			w.draft.set("private Chat draft")
			w.attachment, w.attachmentName = "private attachment", "private.ferro"
			w.history = []turn{{who: "You", body: "private prompt"}, {who: "Codex", body: "Main | Team\n---|---\nprivate | private"}}
			const answer = "private introduction\n\nService | Owner\n--- | ---\nprivate | private\n\nprivate prose\n\nCity | Region\n--- | ---\nParis | West"
			for _, pane := range w.layout.leaves() {
				thread := w.parallel.session(pane.Agent)
				thread.history = []turn{{who: "You", body: "private question"}, {who: agentLabel(pane.Agent), body: answer, report: &requestReport{state: requestComplete, side: true}}}
			}
			thread := w.parallel.threads[w.active().Agent]
			keyboard(w, tcell.KeyCtrlP)
			typeText(w, "Make reply table searchable")
			if w.menu != "Commands" || len(w.options()) != 1 {
				t.Fatal("missing agent table command", w.menu)
			}
			keyboard(w, tcell.KeyEnter)
			if w.menu != replyTablesMenu || len(w.options()) != 2 {
				t.Fatal("missing agent table picker", w.menu, w.notice)
			}
			typeText(w, "Region")
			rows := w.options()
			if len(rows) != 1 || rows[0].label != "City · Region" {
				t.Fatal("wrong reply table options")
			}
			switch mode {
			case "different agent":
				w.focus = 1 - w.focus
			case "changed reply":
				thread.history[1].body = strings.Replace(answer, "Paris", "Lyon", 1)
			case "new side draft":
				thread.draft.set("new side message")
			}
			draft := thread.draft.text()
			if mode == "preview" {
				keyboard(w, tcell.KeyEnter)
			} else {
				rows[0].choose()
			}
			b := &w.mods.builder
			if w.draft.text() != "private Chat draft" || w.attachment != "private attachment" || w.attachmentName != "private.ferro" || thread.draft.text() != draft || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || w.parallel.busy() {
				t.Fatal("unexpected dispatch or draft change")
			}
			if mode != "preview" {
				if w.menu == builderMenu || b.history.Revision() != 0 {
					t.Fatal("stale table choice opened preview")
				}
				return
			}
			if w.menu != builderMenu {
				t.Fatal(w.menu, w.notice)
			}
			m := b.preview.entry.Manifest
			tables, err := m.DashboardTables()
			if err != nil || len(tables) != 1 || len(tables[0].Rows) != 1 || tables[0].Rows[0][0] != "Paris" {
				t.Fatal("wrong preview", err)
			}
			data, err := json.Marshal(m)
			if err != nil || strings.Contains(string(data), "private") {
				t.Fatal("unselected content in draft", err)
			}
		})
	}
}
