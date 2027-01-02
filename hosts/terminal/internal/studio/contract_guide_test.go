package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestContractGuideRoutes(t *testing.T) {
	for i, menu := range []string{dashboardGuide, formGuide, projectBoardsMenu, "Pane bindings", dashboardTemplatesMenu, workflowLibrary} {
		w, _ := templatePreviewFixture(t)
		w.layout, w.focus = node{Pane: "chat"}, 0
		w.draft.set("Show Mod contracts")
		keyboard(w, tcell.KeyEnter)
		rows := w.options()
		if w.menu != "Mod contracts" || len(rows) != 6 {
			t.Fatal("missing local host contract catalog", w.menu)
		}
		s := composerScreen(t, 40, 14)
		w.paint(s)
		if !strings.Contains(screenText(s), rows[i].label) || !strings.Contains(screenText(s), rows[i].detail) {
			t.Fatal("missing label or version", screenText(s))
		}
		choose := rows[i].choose
		choose()
		staged := w.draft.text()
		if w.menu != "" || !w.localDashboardRequest(staged) {
			t.Fatalf("unroutable example %q", staged)
		}
		keyboard(w, tcell.KeyEnter)
		if w.menu != menu || w.busy != "" || w.confirm != nil {
			t.Fatalf("%q routed to %q, expected %q", staged, w.menu, menu)
		}
		choose()
		if w.menu != menu {
			t.Fatal("stale callback active")
		}
	}
}
