package studio

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPackSelectionFlow(t *testing.T) {
	const request = "Export a dashboard pack"
	for _, mode := range []string{"accept", "cancel", "stale second source", "duplicate titles"} {
		t.Run(mode, func(t *testing.T) {
			w, _ := offlineRevisionFixture(t, "chat")
			other, err := mod.Dashboard("Launch notes", []mod.Component{{Kind: "text", Value: "Review the checklist"}})
			if err != nil {
				t.Fatal(err)
			}
			if mode == "duplicate titles" {
				other.Title = "BUILD STATUS"
			}
			other.ID, other.Name = "planning", "Planning"
			if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil || len(entries) != 2 {
				t.Fatal("missing dashboards", err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.attachment = "private notes"
			w.draft.set(request)
			keyboard(w, tcell.KeyEnter)
			if w.menu != "Choose pack dashboards" || !w.localDashboardRequest(request) {
				t.Fatal("missing local pack picker", w.menu, w.notice)
			}
			rows := w.options()
			if len(rows) != 2 {
				t.Fatal("expected two source dashboards", len(rows))
			}
			first, second := entries[1], entries[0]
			if strings.Contains(rows[0].label, first.Name) {
				first, second = second, first
			}
			if !strings.Contains(rows[0].label, second.Name) || !strings.Contains(rows[1].label, first.Name) {
				t.Fatal("missing source names")
			}
			keyboard(w, tcell.KeyDown)
			keyboard(w, tcell.KeyTab)
			keyboard(w, tcell.KeyUp)
			keyboard(w, tcell.KeyTab)
			keyboard(w, tcell.KeyEnter)
			if mode == "duplicate titles" {
				if w.menu != "Choose pack dashboards" || w.input != nil || w.confirm != nil || !strings.Contains(w.notice, "distinct titles") || len(w.mods.launcher.marked) != 2 {
					t.Fatal("expected correction before path entry", w.menu, w.notice)
				}
				return
			}
			if w.menu != "Export dashboard pack" || w.input == nil || w.confirm != nil {
				t.Fatal("missing pack destination field", w.menu, w.notice)
			}
			typeText(w, "team.json")
			keyboard(w, tcell.KeyEnter)
			path := filepath.Join(w.dir, "team.json")
			if w.confirm == nil || !strings.Contains(w.question, first.Name) || !strings.Contains(w.question, second.Name) || !strings.Contains(w.question, path) || !strings.Contains(w.question, "static text") || strings.Contains(w.question, w.attachment) {
				t.Fatal("missing pack review or private context leaked", w.question, w.notice)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("pack created before approval")
			}
			if mode == "stale second source" {
				if err := os.WriteFile(second.Path, []byte(second.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if mode == "cancel" {
				typeText(w, "n")
			} else {
				typeText(w, "y")
			}
			if mode == "accept" {
				saved, err := mod.LoadDashboardTemplates(path)
				if err != nil || len(saved) != 2 {
					t.Fatal("missing exported dashboards", err)
				}
				for i, source := range []mod.Entry{first, second} {
					if saved[i].Title != source.Title || !reflect.DeepEqual(saved[i].View, source.View) {
						t.Fatalf("expected %q in selection position %d, got %q", source.Title, i, saved[i].Title)
					}
				}
				if strings.Contains(string(mustRead(t, path)), w.attachment) {
					t.Fatal("export included private attachment")
				}
			} else if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatal("cancelled or stale review wrote a pack")
			}
			if w.draft.text() != request || w.attachment != "private notes" || w.confirm != nil || len(w.history) != 0 || w.busy != "" || len(w.runs.latest) != 0 || w.mods.builder.request.Prompt != "" {
				t.Fatal("export consumed Chat or dispatched work", w.notice)
			}
		})
	}
}
