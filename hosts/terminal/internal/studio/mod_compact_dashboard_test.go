package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestCompactDashboardOfflineKeyboard(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	metrics := []mod.Component{{Kind: "metric", Binding: "run.build"}, {Kind: "metric", Binding: "run.test"}, {Kind: "metric", Binding: "run.check"}, {Kind: "metric", Binding: "tools.ready"}}
	m, err := mod.Dashboard("Compact", metrics)
	if err != nil || !w.previewDashboardTemplate(m) {
		t.Fatal(err, w.notice)
	}
	b := &w.mods.builder
	keyboard(w, tcell.KeyTab)
	const text = "Make this dashboard more compact"
	submit := func() { typeText(w, text); keyboard(w, tcell.KeyEnter) }
	submit()
	local := func() {
		t.Helper()
		if b.stage != builderChat || b.replies != nil || b.request.Prompt != "" || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 || w.draft.text() != "private draft" {
			t.Fatal("expected local preview only", w.notice)
		}
	}
	local()
	if b.history.Revision() != 2 || b.instruction.text() != "" {
		t.Fatal("expected a local compact revision", w.notice)
	}
	paired := []mod.Component{{Kind: "group", Value: "horizontal", Children: metrics[:2]}, {Kind: "group", Value: "horizontal", Children: metrics[2:]}}
	check := func(want []mod.Component) {
		t.Helper()
		current, ok := b.history.Current()
		if !ok || !reflect.DeepEqual(current.View, want) || !reflect.DeepEqual(b.preview.entry.View, want) {
			t.Fatalf("history and preview must agree with %v, got %v and %v", want, current.View, b.preview.entry.View)
		}
	}
	check(paired)
	keyboard(w, tcell.KeyTab)
	s := composerScreen(t, 60, 24)
	for _, width := range []int{60, 40, 60} {
		s.SetSize(width, 24)
		w.paint(s)
		narrow := width == 40
		wantRows := 4
		if narrow {
			wantRows = 8
		}
		if b.preview.dashboard.total != wantRows || b.preview.dashboard.collapsed != narrow || strings.Contains(screenText(s), "Stacked to fit this pane") != narrow {
			t.Fatalf("wrong preview at width %d: %s", width, screenText(s))
		}
		check(paired)
	}
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyCtrlZ)
	check(metrics)
	keyboard(w, tcell.KeyCtrlY)
	check(paired)
	rev := b.history.Revision()
	w.notice = ""
	submit()
	local()
	check(paired)
	if b.history.Revision() != rev || b.instruction.text() != text || w.notice == "" {
		t.Fatal("no-op must explain and retain the instruction", w.notice)
	}
}

func TestCompactDashboardReviewBoundary(t *testing.T) {
	w, m := templatePreviewFixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	for _, text := range []string{"Make this more compact", "Make this compact", "Make this dashboard more compact and run tests"} {
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, text)
		keyboard(w, tcell.KeyEnter)
		if b.stage != builderReview || b.history.Revision() != 1 || b.replies != nil || !strings.Contains(b.request.Prompt, text) {
			t.Fatalf("expected provider review for %q", text)
		}
		keyboard(w, tcell.KeyEscape)
	}
}
