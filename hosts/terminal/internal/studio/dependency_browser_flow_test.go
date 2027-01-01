package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDependencyBrowserFlow(t *testing.T) {
	w, unrelated := offlineRevisionFixture(t, "chat")
	board, err := mod.Dashboard("Desk", []mod.Component{{Kind: "tabs", Children: []mod.Component{
		{Kind: "group", Label: "Home", Children: []mod.Component{
			{Kind: "text", Value: "private static content"},
			{Kind: "navigate", Value: "agents.menu"},
			{Kind: "metrics", Value: "dashboard:daily"},
		}},
		{Kind: "group", Label: "Checks", Children: []mod.Component{
			{Kind: "navigate", Value: "workflow:release-gate"},
		}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	board.ID, board.Name = "desk", "Desk"
	if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	const request = "Show dependencies for dashboard Desk"
	w.draft.set(request)
	w.attachment = "private attachment"
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Dashboard dependencies" || !w.localDashboardRequest(request) {
		t.Fatal("expected a local dashboard dependency browser", w.menu, w.notice)
	}
	screen := composerScreen(t, 110, 32)
	w.paint(screen)
	text := screenText(screen)
	if len(w.options()) != 2 || !strings.Contains(text, "release-gate") || !strings.Contains(text, "Missing") || !strings.Contains(text, "daily") || strings.Contains(text, unrelated.Name) || strings.Contains(text, "private") || strings.Contains(text, "agents.menu") || strings.Contains(text, "Open Agents") {
		t.Fatal("expected only local references, including the inactive tab", text)
	}
	const query = "release-gate"
	typeText(w, query)
	checkFiltered := func() {
		t.Helper()
		rows := w.options()
		if w.menu != "Dashboard dependencies" || w.query.text() != query || len(rows) != 1 || w.choice != 0 {
			t.Fatal("expected filtered workflow selection", w.menu, w.query.text(), w.choice)
		}
		row := rows[0].label + " " + rows[0].detail
		if !strings.Contains(row, query) || !strings.Contains(row, "Missing") || !strings.Contains(strings.ToLower(row), "workflow") {
			t.Fatal("missing workflow identity or status", row)
		}
	}
	checkFiltered()
	keyboard(w, tcell.KeyEnter)
	if rows := w.options(); w.menu != "Used by dashboards" || len(rows) != 1 || rows[0].label != "Desk" {
		t.Fatal("expected Desk as the only caller of the missing workflow", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	checkFiltered()
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.active().Pane != "chat" || w.draft.text() != request || w.attachment != "private attachment" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" || !unrelated.Current() || !w.modNamed("desk").Current() {
		t.Fatal("lookup consumed Chat, dispatched work or changed a dashboard", w.menu, w.notice)
	}
}
