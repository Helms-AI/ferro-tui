package studio

import (
	"context"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func TestAgentPhaseCounts(t *testing.T) {
	w := fixture(t)
	check := func(live *workspace, phases, summary string) {
		t.Helper()
		counts := live.requestCounts()
		if got := counts.activityLabel(); got != phases {
			t.Errorf("phases %q, want %q", got, phases)
		}
		if got := counts.label(); got != summary {
			t.Errorf("summary %q, want %q", got, summary)
		}
	}
	w.activity = agent.Reading
	w.parallel.session("private-finished").activity = agent.Responding
	check(w, "Idle", "Idle")
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	w.chat.ctx = ctx
	for id, phase := range map[string]agent.Activity{
		"private-search": agent.Searching, "private-search-2": agent.Searching,
		"private-tool": agent.UsingTool, "private-response": agent.Responding,
		"private-unknown": agent.Activity(255), "private-stopping": agent.UsingTool,
	} {
		thread := w.parallel.session(id)
		thread.cancel = func() {}
		thread.activity = phase
	}
	w.parallel.session("private-stopping").stop()
	const mixed = "1 reading · 2 searching · 1 using tools · 1 responding · 1 working · 1 stopping"
	check(w, mixed, "6 active · 1 stopping")
	preview := &workspace{previewCounts: w.requestCounts()}
	stop()
	w.parallel.session("private-response").activity = agent.Working
	check(w, "2 searching · 1 using tools · 2 working · 2 stopping", "5 active · 2 stopping")
	check(preview, mixed, "6 active · 1 stopping")
}
