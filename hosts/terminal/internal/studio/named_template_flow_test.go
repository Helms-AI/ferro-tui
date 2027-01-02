package studio

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestNamedTemplateFlow(t *testing.T) {
	workflow, err := mod.StarterDraft("Mission planning", "Brief")
	if err != nil {
		t.Fatal(err)
	}
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	var dashboard mod.Manifest
	for _, m := range templates {
		if m.Title == "Git dashboard" {
			dashboard, err = mod.Dashboard("Ops", m.View)
			break
		}
	}
	if err != nil || dashboard.Title != "Ops" {
		t.Fatal("missing Git dashboard", err)
	}
	const ops = "Create a dashboard called Ops using template git-dashboard"
	const brief = "Create a workflow called Brief using template mission-planning"
	for _, tc := range []struct {
		request, id, edit string
		want              *mod.Manifest
	}{
		{ops, "ops", "Add the file count", &dashboard},
		{brief, "brief", "Add a toggle called Reviewed", &workflow},
		{request: "Create a dashboard called Ops using template"},
		{request: "Create a workflow called Brief using template unknown"},
		{request: ops + " and save"},
		{request: brief + "; run tests"},
	} {
		t.Run(tc.request, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.prefs.Agent = "offline"
			w.draft.set(tc.request)
			w.attachment = "private notes"
			b := &w.mods.builder
			checkLocal := func() {
				t.Helper()
				if w.attachment != "private notes" || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.parallel.busy() {
					t.Fatal("unexpected dispatch or lost private context", w.notice)
				}
				if files, err := os.ReadDir(w.prefs.ModDirectory); err != nil || len(files) != 0 || len(w.mods.entries) != 0 {
					t.Fatal("unexpected registration or write", err)
				}
			}
			keyboard(w, tcell.KeyEnter)
			if !w.localDashboardRequest(tc.request) {
				t.Error("template creation could escape local routing")
			}
			checkLocal()
			if tc.want == nil {
				if w.menu != "" || w.draft.text() != tc.request || w.notice == "" || strings.Contains(strings.ToLower(w.notice), "agent") || b.history.Revision() != 0 {
					t.Fatal("expected local guidance without losing the invalid request", w.menu, w.notice)
				}
				return
			}
			if w.menu != builderMenu || b.original != nil || b.history.Revision() != 1 || w.draft.text() != "" || !reflect.DeepEqual(b.preview.entry.Manifest, *tc.want) {
				t.Fatal("expected independent named template preview", w.menu, w.notice)
			}
			if b.focus {
				keyboard(w, tcell.KeyTab)
			}
			typeText(w, tc.edit)
			keyboard(w, tcell.KeyEnter)
			if b.history.Revision() != 2 || reflect.DeepEqual(b.preview.entry.Manifest, *tc.want) {
				t.Fatal("expected editable local preview", w.notice)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if !reflect.DeepEqual(b.preview.entry.Manifest, *tc.want) {
				t.Fatal("undo did not restore named starter")
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.mods.wizard.manifest().ID != tc.id {
				t.Fatal("expected exact named ID in save review", w.menu, w.notice)
			}
			checkLocal()
		})
	}
}
