package studio

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestStatusLinkInBuilder(t *testing.T) {
	for _, placement := range []string{"root", "Checks"} {
		t.Run(placement, func(t *testing.T) {
			form := previewExample()
			form.ID, form.Name = "team_brief-2", "Private report"
			w, e := withMod(t, form, nil)
			t.Cleanup(w.mods.stop)
			w.agents = nil
			w.prefs.Agent = "offline"
			w.layout, w.focus = node{Pane: "status"}, 0
			w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
			screen := composerScreen(t, 120, 32)
			w.paint(screen)
			typeText(w, "private-answer")
			keyboard(w, tcell.KeyEnter)
			status := w.paintedStatusForm(w.active(), &e)
			if status == nil || !strings.Contains(status.result, "private-answer") {
				t.Fatal("missing private form result")
			}
			result := status.result
			request := "Add a link to my Status form"
			m, err := mod.DashboardComponentExample("metric")
			if placement == "Checks" {
				request += " to tab Checks"
				m, err = mod.ProjectBoardWithTasks("Project board", []mod.TaskSnapshot{{Title: "Review", Status: "To do"}})
			}
			if err != nil || !w.previewDashboardTemplate(m) {
				t.Fatal(err, w.notice)
			}
			w.paint(screen)
			keyboard(w, tcell.KeyTab)
			typeText(w, request)
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if b.history.Revision() != 2 || w.menu != builderMenu {
				t.Fatal("expected one local link edit", w.menu, w.notice)
			}
			added := b.preview.entry.Manifest
			view := added.View
			if placement == "Checks" {
				if len(view) != 1 || view[0].Kind != "tabs" || len(view[0].Children) != 3 || view[0].Children[2].Label != "Checks" {
					t.Fatal("lost project board tabs")
				}
				view = view[0].Children[2].Children
			}
			if last := view[len(view)-1]; last.Kind != "navigate" || last.Value != "workflow:team_brief-2" {
				t.Fatal("expected fixed workflow ID at requested location")
			}
			raw, err := json.Marshal(added)
			if err != nil || strings.Contains(strings.ToLower(string(raw)), "private") || strings.Contains(string(raw), e.Path) {
				t.Fatal("leaked Status context into dashboard")
			}
			keyboard(w, tcell.KeyCtrlZ)
			if !reflect.DeepEqual(b.preview.entry.Manifest, m) {
				t.Fatal("undo did not restore original dashboard")
			}
			keyboard(w, tcell.KeyCtrlY)
			if !reflect.DeepEqual(b.preview.entry.Manifest, added) {
				t.Fatal("redo lost exact target")
			}
			typeText(w, "Remove the link to my Status form")
			keyboard(w, tcell.KeyEnter)
			if !reflect.DeepEqual(b.preview.entry.Manifest, m) {
				t.Fatal("remove did not restore original dashboard", w.notice)
			}
			for _, turn := range b.turns {
				if strings.Contains(turn.request+turn.result, "private-answer") {
					t.Fatal("private answer entered history")
				}
			}
			if status.fields["who"].text() != "private-answer" || status.result != result || w.modContext(e.ID).body != "" || b.request.Prompt != "" || b.replies != nil || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 || !e.Current() {
				t.Fatal("changed private form or dispatched work")
			}
		})
	}
}
