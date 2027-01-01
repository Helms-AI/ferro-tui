package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestDashboardEditLocalLinks(t *testing.T) {
	for _, tc := range []struct{ label, id string }{
		{"Paused Mods", "mods.paused"},
		{"Saved workflows", "workflows.saved"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "chat")
			w.attachment = "private"
			typeText(w, "Edit dashboard Quality: Add a link to "+tc.label)
			keyboard(w, tcell.KeyEnter)
			b := &w.mods.builder
			if b.history.Revision() != 2 || len(b.preview.entry.View) != 2 || b.preview.entry.View[1].Value != tc.id || !strings.Contains(b.turns[len(b.turns)-1].result, tc.label+" link 0 → 1") {
				t.Fatal("missing local navigation", b.turns, w.notice)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if !reflect.DeepEqual(b.preview.entry.View, e.View) {
				t.Fatal("undo failed")
			}
			keyboard(w, tcell.KeyCtrlY)
			typeText(w, "Remove the link to "+tc.label)
			keyboard(w, tcell.KeyEnter)
			if !reflect.DeepEqual(b.preview.entry.View, e.View) || !strings.Contains(b.turns[len(b.turns)-1].result, tc.label+" link 1 → 0") {
				t.Fatal("remove failed", b.turns, w.notice)
			}
			keyboard(w, tcell.KeyCtrlZ)
			if len(b.preview.entry.View) != 2 || b.preview.entry.View[1].Kind != "navigate" || b.preview.entry.View[1].Value != tc.id {
				t.Fatal("undo removal failed")
			}
			keyboard(w, tcell.KeyCtrlY)
			if !reflect.DeepEqual(b.preview.entry.View, e.View) {
				t.Fatal("redo removal failed")
			}
			if !e.Current() || w.attachment != "private" || len(w.history) != 0 || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 || b.replies != nil {
				t.Fatal("unexpected dispatch or write")
			}
		})
	}
}

func TestDashboardDestinationChangeSummary(t *testing.T) {
	before, _ := mod.Dashboard("One", []mod.Component{{Kind: "navigate", Value: "dashboards.saved"}})
	after, _ := mod.Dashboard("One", []mod.Component{{Kind: "navigate", Value: "mods.paused"}})
	got := designSummary(before, after)
	if !strings.Contains(got, "Paused Mods link 0 → 1") || !strings.Contains(got, "Saved dashboards link 1 → 0") {
		t.Fatal(got)
	}
}
