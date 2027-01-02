package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestSelectedTabProjection(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	m, err := mod.DashboardComponentExample("metric")
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "live", "Pulse"
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	board, err := mod.ProjectBoardWithTasks("Board", []mod.TaskSnapshot{{Title: "Review", Status: "To do"}})
	if err != nil || !w.previewDashboardTemplate(board) {
		t.Fatal(err, w.notice)
	}
	screen := composerScreen(t, 120, 32)
	b := &w.mods.builder
	b.preview.selectRootTab(1)
	w.paint(screen)
	keyboard(w, tcell.KeyTab)
	for _, tc := range []struct{ name, hint string }{{"Missing", "saved dashboard"}, {"Quality", "own metrics"}, {"Pulse", ""}} {
		instruction := "Add live metrics from dashboard " + tc.name + " to this tab"
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, instruction)
		keyboard(w, tcell.KeyEnter)
		if tc.hint != "" && (!strings.Contains(w.notice, tc.hint) || b.history.Revision() != 1 || b.instruction.text() != instruction) {
			t.Fatal(w.notice, b.history.Revision())
		}
	}
	children := rootTabs(b.preview.entry.Manifest)[1].Children
	if last := children[len(children)-1]; last.Kind != "metrics" || last.Value != "dashboard:live" || b.history.Revision() != 2 || b.preview.dashboard.tabs["/0"] != 1 {
		t.Fatal(w.notice, last)
	}
}
