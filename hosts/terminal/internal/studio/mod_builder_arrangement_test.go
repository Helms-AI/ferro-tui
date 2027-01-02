package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestBuilderMetricLayoutReceipts(t *testing.T) {
	pair := func(layout string) mod.Component {
		return mod.Component{Kind: "group", Value: layout, Children: []mod.Component{{Kind: "metric", Binding: "run.build"}, {Kind: "metric", Binding: "run.test"}}}
	}
	dashboard := func(layouts ...string) mod.Manifest {
		t.Helper()
		var rows []mod.Component
		for _, layout := range layouts {
			rows = append(rows, pair(layout))
		}
		m, err := mod.Dashboard("Stats", rows)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	across, stacked := dashboard("horizontal"), dashboard("vertical")
	mixed, both := dashboard("vertical", "horizontal"), dashboard("horizontal", "horizontal")
	for _, tc := range []struct {
		before, after mod.Manifest
		want          string
	}{
		{across, stacked, "Metric layout · stacked"},
		{stacked, across, "Metric layout · side by side"},
		{both, mixed, "Side-by-side metrics 4 → 2"},
	} {
		if got := designSummary(tc.before, tc.after); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestBuilderMetricArrangement(t *testing.T) {
	w, m := templatePreviewFixture(t)
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	s := composerScreen(t, 40, 14)
	for i, text := range []string{
		"Stack the metrics", "Undo", "Redo", "Put the metrics side by side",
		"Stack metrics vertically", "Arrange metrics side by side",
		"Stack the metrics vertically", "Put metrics side by side",
		"Stack metrics", "Arrange the metrics side by side",
	} {
		typeText(w, text)
		keyboard(w, tcell.KeyEnter)
		if b.stage != builderChat || b.replies != nil || b.request.Prompt != "" || len(b.turns) != i+1 || b.instruction.text() != "" || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 {
			t.Fatalf("expected one local change for %q: %s", text, w.notice)
		}
		want := "stacked"
		if i%2 != 0 {
			want = "side by side"
		}
		w.paint(s)
		if !strings.Contains(b.turns[i].result, want) || !strings.Contains(screenText(s), want) || (b.preview.entry.View[0].Value == "horizontal") != (i%2 != 0) {
			t.Fatalf("%q receipt or preview incorrect: %s", text, screenText(s))
		}
	}
}

func TestMetricArrangementReviewBoundary(t *testing.T) {
	w, m := templatePreviewFixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.prefs.Agent = "codex"
	if !w.previewDashboardTemplate(m) {
		t.Fatal(w.notice)
	}
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	typeText(w, "Put metrics side by side")
	keyboard(w, tcell.KeyEnter)
	if b.stage != builderChat || b.history.Revision() != 1 || b.instruction.text() != "Put metrics side by side" || w.notice == "" {
		t.Fatal("no-op must stay local without consuming the instruction")
	}
	for _, text := range []string{"Stack metrics then run tests", "Add a chart and put the metrics side by side", "Stack the metrics in the first tab", "Can we stack metrics?"} {
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, text)
		keyboard(w, tcell.KeyEnter)
		if b.stage != builderReview || b.history.Revision() != 1 || b.replies != nil || !strings.Contains(b.request.Prompt, text) {
			t.Fatalf("non-local edit %q must reach review", text)
		}
		keyboard(w, tcell.KeyEscape)
	}
}
