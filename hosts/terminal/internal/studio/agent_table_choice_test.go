package studio

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestAgentTableChoice(t *testing.T) {
	w := comparison(t).workspace
	t.Cleanup(w.parallel.stop)
	w.draft.set("private Chat draft")
	w.attachment, w.attachmentName = "private attachment", "private.ferro"
	const unrelated = "Service | Owner\n--- | ---\nprivate | Core"
	w.history = []turn{{who: "You", body: "private question"}, {who: "Codex", body: unrelated}}
	for i, pane := range w.layout.leaves() {
		thread := w.parallel.session(pane.Agent)
		body := unrelated
		if i == w.focus {
			body = "private introduction\n\n" + unrelated + "\n\nprivate commentary\n\n| City | Region |\n| --- | --- |\n| Paris | West |\n\nprivate conclusion"
		}
		thread.history = []turn{
			{who: "You", body: "private previous prompt"}, {who: agentLabel(pane.Agent), body: unrelated},
			{who: "You", body: "private selected prompt"}, {who: agentLabel(pane.Agent), body: body, report: &requestReport{side: true, state: requestComplete}},
		}
	}
	keyboard(w, tcell.KeyCtrlP)
	const command = "Make reply table searchable"
	typeText(w, command)
	if rows := w.options(); len(rows) != 1 || rows[0].label != command {
		t.Fatal("missing focused agent table action", w.menu, len(rows))
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != replyTablesMenu || len(w.options()) != 2 || w.draft.text() != "private Chat draft" {
		t.Fatal("expected two tables from the selected answer and preserved draft", w.menu, w.notice)
	}
	for _, row := range w.options() {
		if strings.Contains(row.label+row.detail, "private") || strings.Contains(row.label+row.detail, "Paris") {
			t.Fatal("exposed data in picker")
		}
	}
	typeText(w, "Region")
	if rows := w.options(); len(rows) != 1 || !strings.Contains(rows[0].label, "Region") {
		t.Fatal("failed to narrow tables by header")
	}
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	m, ok := b.history.Current()
	if w.menu != builderMenu || !ok || b.history.Revision() != 1 || w.confirm != nil || w.busy != "" || w.parallel.busy() || b.request.Prompt != "" {
		t.Fatal("expected local unsaved preview", w.menu, w.notice)
	}
	if w.draft.text() != "private Chat draft" || w.attachment != "private attachment" || w.attachmentName != "private.ferro" {
		t.Fatal("changed Chat draft or attachment")
	}
	tables, err := m.DashboardTables()
	if err != nil || len(tables) != 1 || !slices.Equal(tables[0].Columns, []string{"City", "Region"}) || len(tables[0].Rows) != 1 || !slices.Equal(tables[0].Rows[0], []string{"Paris", "West"}) {
		t.Fatal("expected only the selected table", err)
	}
	raw, err := json.Marshal(m)
	if err != nil || strings.Contains(string(raw), "private") || strings.Contains(string(raw), "Service") {
		t.Fatal("unselected content in serialized draft", err)
	}
}
