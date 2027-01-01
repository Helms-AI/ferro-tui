package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestDashboardGuidePreview(t *testing.T) {
	for _, tc := range []struct {
		query                        string
		next                         bool
		kind, binding, action, value string
	}{
		{"mods.paused", false, "metric", "mods.paused", "", ""},
		{"mods.paused", true, "navigate", "", "", "mods.paused"},
		{"Button · test", false, "button", "", "test", ""},
		{"Component · table", false, "table", "", "", ""},
		{"Component · tabs", false, "tabs", "", "", ""},
		{"Component · metrics", false, "metrics", "", "", "dashboard:project-pulse"},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			w.attachment = "private notes"
			w.draft.set("/mod capabilities")
			w.submit()
			typeText(w, tc.query)
			if tc.next {
				keyboard(w, tcell.KeyDown)
			}
			s := composerScreen(t, 40, 14)
			w.paint(s)
			if got := screenText(s); !strings.Contains(got, "Tab Preview") || !strings.Contains(got, "Enter Draft") {
				t.Fatal(got)
			}
			keyboard(w, tcell.KeyTab)
			b := &w.mods.builder
			if w.menu != builderMenu || b.history.Revision() != 1 || len(b.preview.entry.View) != 1 || w.attachment != "private notes" || len(w.history) != 0 || w.confirm != nil || w.busy != "" || b.request.Prompt != "" {
				t.Fatal(w.menu, w.notice)
			}
			node := b.preview.entry.View[0]
			if node.Kind != tc.kind || node.Binding != tc.binding || node.Action != tc.action || node.Value != tc.value {
				t.Fatal(node)
			}
			w.paint(s)
			keyboard(w, tcell.KeyEnter)
			if w.busy != "" || w.confirm != nil || w.menu != builderMenu || len(w.runs.latest) > 0 {
				t.Fatal("example executed")
			}
		})
	}
}

func TestDashboardGuidePreviewGuards(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("/mod capabilities")
	w.submit()
	typeText(w, "zzz")
	keyboard(w, tcell.KeyTab)
	if w.menu != dashboardGuide {
		t.Fatal(w.menu)
	}
	keyboard(w, tcell.KeyCtrlU)
	w.busy = "existing"
	keyboard(w, tcell.KeyTab)
	if w.menu != dashboardGuide || w.busy != "existing" || w.mods.builder.history.Revision() != 0 {
		t.Fatal(w.menu, w.notice)
	}
}
