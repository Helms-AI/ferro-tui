package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStarterGuideFlow(t *testing.T) {
	for _, tc := range []struct {
		kind, id, title string
		schema          int
	}{
		{"dashboard", "git-dashboard", "Git dashboard", 2},
		{"workflow", "mission-planning", "Mission planning", 1},
	} {
		for _, route := range []string{"stage", "direct"} {
			t.Run(tc.id+"/"+route, func(t *testing.T) {
				w, _ := templatePreviewFixture(t)
				w.layout, w.focus = node{Pane: "chat"}, 0
				w.prefs.Agent = "offline"
				w.attachment = "private notes"
				const request = "Show starter templates"
				w.draft.set(request)
				b := &w.mods.builder
				checkLocal := func() {
					t.Helper()
					if w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.parallel.busy() {
						t.Fatal("unexpected dispatch or lost context", w.notice)
					}
					if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
						t.Fatal("unexpected registration or write", err)
					}
				}
				open := func() {
					t.Helper()
					keyboard(w, tcell.KeyEnter)
					if w.menu != "Starter templates" || !w.localDashboardRequest(request) || len(w.options()) != 14 || b.history.Revision() != 0 {
						t.Fatal("expected 14 local starter templates", w.menu, w.notice)
					}
					typeText(w, tc.id)
					if rows := w.options(); len(rows) != 1 || !strings.Contains(rows[0].label, tc.title) {
						t.Fatal("expected one matching starter by ID", tc.id)
					}
					checkLocal()
				}
				open()
				keyboard(w, tcell.KeyEscape)
				if w.menu != "" || w.draft.text() != request || b.history.Revision() != 0 {
					t.Fatal("cancel lost original request or created a preview")
				}
				checkLocal()
				open()
				var stagedTitle string
				if route == "stage" {
					keyboard(w, tcell.KeyEnter)
					staged := w.draft.text()
					rest, named := strings.CutPrefix(staged, "Create a "+tc.kind+" called ")
					title, template, ok := strings.Cut(rest, " using template ")
					stagedTitle = title
					if w.menu != "" || !named || !ok || strings.TrimSpace(title) == "" || template != tc.id && template != tc.title || !w.localDashboardRequest(staged) || b.history.Revision() != 0 {
						t.Fatal("expected editable named starter request", w.menu, staged)
					}
					checkLocal()
					keyboard(w, tcell.KeyEnter)
				} else {
					keyboard(w, tcell.KeyTab)
				}
				preview := b.preview.entry.Manifest
				if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || preview.Title == "" || route == "stage" && preview.Title != stagedTitle {
					t.Fatal("missing local preview", w.menu, w.notice)
				}
				want, err := mod.BundledDraft(mod.StarterRequest{SchemaVersion: tc.schema, Template: tc.id, Title: preview.Title})
				if err != nil || !reflect.DeepEqual(preview, want) {
					t.Fatal("preview differs from selected starter", tc.id, err)
				}
				checkLocal()
			})
		}
	}
}
