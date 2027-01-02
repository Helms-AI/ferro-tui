package studio

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSingleAgentTable(t *testing.T) {
	w := comparison(t).workspace
	t.Cleanup(w.parallel.stop)
	pane := w.active()
	s := w.parallel.session(pane.Agent)
	s.history = []turn{{who: "You", body: "List services"}, {who: agentLabel(pane.Agent), body: "Service | Owner\n--- | ---\nAPI | Core", report: &requestReport{side: true, state: requestComplete}}}
	w.draft.set("private draft")
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Make reply table searchable")
	if len(w.options()) != 1 {
		t.Fatal("agent table command missing")
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || w.draft.text() != "private draft" || w.mods.builder.preview.entry.Title != "Agent table" {
		t.Fatal(w.menu, w.notice)
	}
}
