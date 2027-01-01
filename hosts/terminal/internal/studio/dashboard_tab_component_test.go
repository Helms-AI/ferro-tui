package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTargetedDashboardEdit(t *testing.T) {
	for _, tc := range []struct{ request, kind, id string }{
		{"Add the file count to this tab", "metric", "workspace.files"},
		{"Add a build button to tab Checks", "button", "build"},
		{"Add a link to workflow brief to tab Checks", "navigate", "workflow:brief"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			m, err := mod.DashboardComponentExample("tabs")
			if err != nil || !w.previewDashboardTemplate(m) {
				t.Fatal(err, w.notice)
			}
			b := &w.mods.builder
			s := composerScreen(t, 120, 28)
			w.paint(s)
			if tc.kind == "metric" {
				keyboard(w, tcell.KeyRight)
				w.paint(s)
			}
			keyboard(w, tcell.KeyTab)
			typeText(w, tc.request)
			keyboard(w, tcell.KeyEnter)
			view := b.preview.entry.View
			if b.history.Revision() != 2 || len(view) != 1 || len(view[0].Children[0].Children) != 2 || len(view[0].Children[1].Children) != 3 {
				t.Fatal(b.turns, w.notice)
			}
			item := view[0].Children[1].Children[2]
			if item.Kind != tc.kind || item.Binding+item.Value+item.Action != tc.id || !strings.Contains(b.turns[len(b.turns)-1].result, "Checks") {
				t.Fatal(item, b.turns)
			}
			w.paint(s)
			if b.preview.dashboard.tabs["/0"] != 1 {
				t.Fatal("edited tab not visible")
			}
			keyboard(w, tcell.KeyCtrlZ)
			if len(b.preview.entry.View[0].Children[1].Children) != 2 || w.confirm != nil || len(w.runs.latest) != 0 || b.request.Prompt != "" || w.busy != "" {
				t.Fatal("undo or privacy")
			}
		})
	}
}
func TestUnpaintedTabReference(t *testing.T) {
	m, _ := mod.DashboardComponentExample("tabs")
	w, _ := templatePreviewFixture(t)
	w.previewDashboardTemplate(m)
	keyboard(w, tcell.KeyTab)
	typeText(w, "Add the file count to this tab")
	keyboard(w, tcell.KeyEnter)
	if w.mods.builder.history.Revision() != 1 || !strings.Contains(w.notice, "Select a top-level tab") {
		t.Fatal(w.notice)
	}
}
