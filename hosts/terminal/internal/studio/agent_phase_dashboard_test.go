package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestAgentActivityDashboard(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.previewNamedDashboard("Project Pulse")
	typeText(w, "Add agent activity")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if b.history.Revision() != 2 || !mod.HasDashboardMetric(b.preview.entry.View, "agents.activity") || b.request.Prompt != "" {
		t.Fatal("missing local edit", w.notice)
	}
	a := w.parallel.session("private-agent")
	a.live.WriteString("private-stream")
	a.activity = agent.Reading
	a.cancel = func() {}
	w.chat.ctx = t.Context()
	w.activity = agent.Responding
	isolated := &workspace{previewCounts: w.requestCounts()}
	a.stop()
	if f := w.observe("agents.activity"); f.value != "1 responding · 1 stopping" || f.at.IsZero() {
		t.Fatal("stale activity", f)
	}
	e := &mod.Entry{Manifest: mod.Manifest{View: []mod.Component{{Kind: "metric", Binding: "agents.activity"}, {Kind: "text", Value: "After"}}}}
	for _, cols := range []int{22, 64} {
		var d dashboardView
		frame := dashboardScreen(t, &d, isolated, e, cols, 8, true)
		normalized := strings.Join(strings.Fields(frame), " ")
		for _, want := range []string{"Agent activity", "1 reading", "1 responding", "After"} {
			if !strings.Contains(normalized, want) || strings.Contains(frame, "private") || strings.Contains(frame, "…") {
				t.Fatalf("%d missing %s: %q", cols, want, frame)
			}
		}
	}
}
