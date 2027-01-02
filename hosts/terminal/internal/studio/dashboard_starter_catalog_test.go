package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardStarterCatalogOffline(t *testing.T) {
	templates, err := mod.DashboardTemplates()
	if err != nil || len(templates) == 0 {
		t.Fatal("expected bundled templates", err)
	}
	check := func(t *testing.T, request string, want *mod.Manifest) {
		t.Helper()
		w, _ := templatePreviewFixture(t)
		w.layout, w.focus = node{Pane: "chat"}, 0
		w.prefs.Agent = "offline"
		w.attachment = "private notes"
		w.draft.set(request)
		if !w.localDashboardRequest(request) {
			t.Error("template request could escape local routing")
		}
		keyboard(w, tcell.KeyEnter)
		b := &w.mods.builder
		if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 || w.layout.Pane != "chat" {
			t.Fatal("template wrote or registered a Mod", err)
		}
		if w.attachment != "private notes" || w.confirm != nil || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || b.request.Prompt != "" || b.replies != nil || w.parallel.busy() {
			t.Fatal("template preview dispatched work or consumed unrelated context", w.notice)
		}
		if want == nil {
			if w.menu != "" || w.notice == "" || w.draft.text() != request || b.history.Revision() != 0 {
				t.Fatal("invalid request should retain draft and show local guidance", w.menu, w.notice)
			}
			return
		}
		if w.menu != builderMenu || b.stage != builderChat || b.original != nil || b.history.Revision() != 1 || !reflect.DeepEqual(b.preview.entry.Manifest, *want) {
			t.Fatal("expected fresh preview of bundled template", want.Title, w.menu, w.notice)
		}
	}
	const prefix = "Preview dashboard template"
	for _, template := range templates {
		id := strings.ReplaceAll(strings.ToLower(template.Title), " ", "-")
		for _, name := range []string{template.Title, id} {
			t.Run(name, func(t *testing.T) { check(t, prefix+" "+name, &template) })
		}
	}
	for _, suffix := range []string{"", " Unknown template", " project-pulse and save", " Git dashboard; run tests", " Agent monitor\nOpen files"} {
		t.Run("invalid"+suffix, func(t *testing.T) { check(t, prefix+suffix, nil) })
	}
}
