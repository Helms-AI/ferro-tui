package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestReplaceMetricReceipt(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.Dashboard("Quality", []mod.Component{{Kind: "group", Children: []mod.Component{{Kind: "metric", Binding: "run.test"}, {Kind: "button", Action: "test"}}}})
	if err != nil || !w.previewDashboardTemplate(m) {
		t.Fatal(err, w.notice)
	}
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	s := composerScreen(t, 40, 14)
	for _, step := range []struct{ request, id, receipt string }{
		{"Replace the Tests metric with Tools", "tools.ready", "Last test → Tools"},
		{"Undo", "run.test", "Tools → Last test"},
		{"Redo", "tools.ready", "Last test → Tools"},
	} {
		typeText(w, step.request)
		keyboard(w, tcell.KeyEnter)
		if b.preview.entry.View[0].Children[0].Binding != step.id || b.request.Prompt != "" || b.stage != builderChat || w.busy != "" || len(w.runs.latest) != 0 {
			t.Fatal("expected local replacement", step.request, w.notice)
		}
		w.paint(s)
		if !strings.Contains(screenText(s), step.receipt) {
			t.Fatal(screenText(s))
		}
	}
	text := "Replace the Tests metric with Build"
	typeText(w, text)
	keyboard(w, tcell.KeyEnter)
	if b.instruction.text() != text || b.stage != builderChat || w.notice == "" {
		t.Fatal("keep failed edit local and editable")
	}
}

func TestMetricChangeSummary(t *testing.T) {
	makeView := func(binding string) mod.Manifest {
		m, err := mod.Dashboard("Status", []mod.Component{{Kind: "metric", Binding: binding}})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	if summary := designSummary(makeView("run.build"), makeView("run.check")); !strings.Contains(summary, "Last build → Last check") {
		t.Fatal(summary)
	}
}
