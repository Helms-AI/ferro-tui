package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestExportPackReferences(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	register := func(id, name string, view []mod.Component) {
		t.Helper()
		board, err := mod.Dashboard(name, view)
		if err != nil {
			t.Fatal(err)
		}
		board.ID, board.Name = id, name
		if err := w.modCatalog().Create(t.TempDir(), board); err != nil {
			t.Fatal(err)
		}
	}
	register("planning", "Planning", []mod.Component{
		{Kind: "tabs", Children: []mod.Component{
			{Kind: "group", Label: "Start", Children: []mod.Component{
				{Kind: "navigate", Value: "layouts.saved"},
				{Kind: "navigate", Value: "dashboard:source"},
			}},
			{Kind: "group", Label: "Later", Children: []mod.Component{
				{Kind: "navigate", Value: "workflow:brief"},
				{Kind: "metrics", Value: "dashboard:metrics-only"},
			}},
		}},
	})
	register("checks", "Checks", []mod.Component{
		{Kind: "metrics", Value: "dashboard:source"},
		{Kind: "navigate", Value: "theme:cobalt"},
		{Kind: "navigate", Value: "themes.preview"},
	})
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 2 {
		t.Fatal("expected two dashboards", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	const request = "Export a dashboard pack"
	w.draft.set(request)
	w.attachment = "private notes"
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Choose pack dashboards" || len(w.options()) != 2 {
		t.Fatal("missing dashboard picker", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Export dashboard pack" || w.input == nil {
		t.Fatal("missing export path field", w.menu, w.notice)
	}
	typeText(w, "team.json")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "Planning") || !strings.Contains(w.question, "Checks") {
		t.Fatal("missing two-dashboard review", w.question, w.notice)
	}
	for _, id := range []string{"dashboard:source", "workflow:brief", "dashboard:metrics-only"} {
		if strings.Count(w.question, id) != 1 {
			t.Errorf("expected one reference to %s in %q", id, w.question)
		}
	}
	for _, excluded := range []string{"layouts.saved", "themes.preview", "theme:cobalt", w.attachment} {
		if strings.Contains(w.question, excluded) {
			t.Errorf("unexpected %q in review", excluded)
		}
	}
	if !strings.Contains(strings.ToLower(w.question), "registrations are not included") {
		t.Error("review omitted registration disclosure", w.question)
	}
	typeText(w, "n")
	if _, err := os.Stat(filepath.Join(w.dir, "team.json")); !os.IsNotExist(err) {
		t.Fatal("cancelled export wrote a file", err)
	}
	if w.confirm != nil || w.draft.text() != request || w.attachment != "private notes" || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 {
		t.Fatal("cancel consumed Chat or dispatched work")
	}
}
