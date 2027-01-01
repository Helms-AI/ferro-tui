package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardUsageFromChat(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	for _, item := range []struct{ name, id, link string }{
		{"Desk", "release-room", "workflow:lost"},
		{"Operations", "ops", "workflow:lost"},
		{"Other", "other", "dashboard:lost"},
	} {
		m, err := mod.Dashboard(item.name, []mod.Component{{Kind: "navigate", Value: item.link}})
		if err != nil {
			t.Fatal(err)
		}
		m.ID, m.Name = item.id, item.name
		if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	const request = "Which dashboards use workflow lost?"
	w.attachment = "private attachment"
	w.draft.set(request)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Used by dashboards" || !w.localDashboardRequest(request) {
		t.Fatal("expected local dashboard usage picker", w.menu, w.notice)
	}
	s := composerScreen(t, 60, 20)
	w.paint(s)
	text := screenText(s)
	if len(w.options()) != 2 || !strings.Contains(text, "Desk") || !strings.Contains(text, "Operations") || strings.Contains(text, "Other") {
		t.Fatal("expected only dashboards referencing the missing workflow", text)
	}
	typeText(w, "release-room")
	if rows := w.options(); len(rows) != 1 || rows[0].label != "Desk" {
		t.Fatal("expected the ID filter to isolate Desk")
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != diagnosisMenu || !w.mods.diagnosis.matches(w.modNamed("release-room")) {
		t.Fatal("expected diagnosis for Desk", w.menu, w.notice)
	}
	if w.draft.text() != request || w.attachment != "private attachment" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" {
		t.Fatal("lookup consumed or sent private Chat context")
	}
}
