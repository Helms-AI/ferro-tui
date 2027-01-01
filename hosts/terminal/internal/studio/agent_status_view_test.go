package studio

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func agentStatusScreen(t *testing.T, w *workspace, cols, rows int) string {
	t.Helper()
	s := composerScreen(t, cols, rows)
	p := painter{s, defaults().palette(), cols, rows}
	w.drawAgentStatus(p, rect{0, 0, cols, rows})
	s.Show()
	return screenText(s)
}

func TestAgentStatusViewIdle(t *testing.T) {
	w := &workspace{busy: "private tool", scroll: 90}
	w.draft.set("private prompt")
	text := agentStatusScreen(t, w, 36, 10)
	for _, want := range []string{"Agent activity", "Idle", "Chat", "Agents"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s in %s", want, text)
		}
	}
	if w.scroll != 0 || w.parallel.threads != nil || w.parallel.events != nil || strings.Contains(text, "private") {
		t.Fatal("idle status leaked private state or created sessions")
	}
}

func TestAgentStatusViewActive(t *testing.T) {
	w := &workspace{activity: agent.Reading, busy: "private prompt", started: time.Now().Add(-time.Hour)}
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	w.chat.ctx = ctx
	w.details.ProviderID = "codex"
	w.live.WriteString("private response")
	w.history = []turn{{body: "private history"}}
	w.parallel.threads = map[string]*agentThread{
		"private-provider": {cancel: func() {}, activity: agent.Activity(255)},
		"codex":            {cancel: func() {}, activity: agent.UsingTool, history: []turn{{body: "private tool"}}},
		"claude":           {cancel: func() {}, activity: agent.Searching, started: time.Now().Add(-2 * time.Hour)},
		"ollama":           {activity: agent.Responding},
	}
	text := agentStatusScreen(t, w, 68, 12)
	for _, want := range []string{"4 active", "Chat · Codex · Reading files · 1h", "Side · Claude Code · Searching · 2h", "Side · Codex · Using a tool", "Side · Agent · Working"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s in %s", want, text)
		}
	}
	if strings.Index(text, "Chat ·") > strings.Index(text, "Side · Claude") || strings.Index(text, "Side · Claude") > strings.Index(text, "Side · Codex") || strings.Contains(text, "private") || strings.Contains(text, "Ollama") || strings.Contains(text, "Responding") {
		t.Fatal("wrong ordering or leaked data", text)
	}
	stop()
	w.parallel.threads["claude"].stopped = true
	text = agentStatusScreen(t, w, 36, 10)
	for _, want := range []string{"2 active · 2 stopping", "Chat · Codex", "Side · Claude Code", "Stopping · 2h", "Using a tool"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %s in %s", want, text)
		}
	}
	if strings.Contains(text, "…") || strings.Contains(text, "private") {
		t.Fatal("clipped or private content", text)
	}
	w.scroll = 100
	text = agentStatusScreen(t, w, 36, 5)
	if w.scroll <= 0 || w.scroll >= 100 || !strings.Contains(text, "Agent activity") || !strings.Contains(text, "Working") || strings.Contains(text, "private") {
		t.Fatal("failed to scroll safely", text)
	}
}
