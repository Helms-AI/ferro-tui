package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestRemoveMetricFromChatPreview(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.Dashboard("Quality", []mod.Component{{Kind: "group", Children: []mod.Component{{Kind: "metric", Binding: "run.test"}, {Kind: "button", Action: "test"}}}})
	if err != nil || !w.previewDashboardTemplate(m) {
		t.Fatal(err, w.notice)
	}
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	s := composerScreen(t, 40, 14)
	for _, step := range []struct {
		request, receipt string
		count            int
	}{
		{"Remove the Tests metric", "Metrics 1 → 0", 1},
		{"Undo", "Metrics 0 → 1", 2},
		{"Redo", "Metrics 1 → 0", 1},
	} {
		typeText(w, step.request)
		keyboard(w, tcell.KeyEnter)
		view := b.preview.entry.View[0].Children
		if len(view) != step.count || view[len(view)-1].Action != "test" || b.request.Prompt != "" || b.stage != builderChat || w.busy != "" || len(w.runs.latest) != 0 {
			t.Fatal("expected local removal with retained button", step.request, w.notice)
		}
		w.paint(s)
		if !strings.Contains(screenText(s), step.receipt) {
			t.Fatal(screenText(s))
		}
	}
	text := "Remove run.test"
	typeText(w, text)
	keyboard(w, tcell.KeyEnter)
	if b.instruction.text() != text || b.stage != builderChat || w.notice == "" {
		t.Fatal("keep missing source local and editable")
	}
}
