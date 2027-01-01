package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestNamedThemeGuards(t *testing.T) {
	for _, target := range []string{"Unknown", "High Contrast and save", "#dc2626"} {
		t.Run(target, func(t *testing.T) {
			w, _ := templatePreviewFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			request := "Build a dashboard with a link to theme " + target
			original := w.prefs.Theme
			w.draft.set(request)
			w.attachment = "private notes"
			w.notice = ""
			if !w.localDashboardRequest(request) {
				t.Error("theme request could escape local follow-up routing")
			}
			w.submit()
			b := &w.mods.builder
			if w.menu != "" || w.draft.text() != request || w.attachment != "private notes" || b.history.Revision() != 0 || w.prefs.Theme != original || !strings.Contains(strings.ToLower(w.notice), "theme") {
				t.Error("expected a local theme correction with the draft intact", w.menu, w.notice)
			}
			if w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
				t.Fatal("invalid theme request dispatched work")
			}
		})
	}
}

func TestNamedThemeLinkReview(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	board, err := mod.Dashboard("Appearance", []mod.Component{{Kind: "text", Value: "Preferences"}})
	if err != nil || !w.previewDashboardTemplate(board) {
		t.Fatal(err, w.notice)
	}
	original := w.prefs.Theme
	w.attachment = "private notes"
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	edit := func(request string, rev uint64) {
		t.Helper()
		typeText(w, request)
		keyboard(w, tcell.KeyEnter)
		if w.menu != builderMenu || b.history.Revision() != rev || b.instruction.text() != "" {
			t.Fatal("expected local theme link edit", w.notice)
		}
		if w.prefs.Theme != original || w.draft.text() != "private draft" || w.attachment != "private notes" || w.confirm != nil || w.busy != "" || b.request.Prompt != "" || b.replies != nil || len(w.history) != 0 || len(w.runs.latest) != 0 {
			t.Fatal("theme link edit changed preferences, consumed Chat or dispatched work")
		}
	}
	edit("Add a link to theme High Contrast", 2)
	m := b.preview.entry.Manifest
	if len(m.View) != 2 || m.View[1].Kind != "navigate" || m.View[1].Value != "theme:high-contrast" {
		t.Fatal("missing canonical theme link")
	}
	lines := (dependencyReview{}).dashboardReviewDetails(m)
	if !strings.Contains(strings.Join(lines, "\n"), "High Contrast") {
		t.Errorf("review omitted the suggested theme: %q", lines)
	}
	edit("Remove the link to theme High Contrast", 3)
	if !reflect.DeepEqual(b.preview.entry.Manifest, board) {
		t.Fatal("theme removal changed other dashboard content")
	}
}
