package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestProviderOverviewAndAllFields(t *testing.T) {
	w := requestFixture(t, "claude")
	in, cache, duration, api, limit := int64(312), int64(1895), int64(7500), int64(4350), int64(200000)
	usage, cost := .42, .014725
	w.details = agent.Details{ProviderID: "claude", Model: "claude-current", DurationMS: &duration, APIDurationMS: &api,
		InputTokens: &in, CachedTokens: &cache, ContextLimit: &limit, CostUSD: &cost, ServiceTier: "standard",
		Version: "3.5.1", ToolCalls: 3, Tools: []string{"Read", "Glob"}, Effort: "high",
		Models:     []agent.ModelUsage{{Model: "main-family", InputTokens: &in}, {Model: "helper-family", CachedTokens: &cache}},
		RateLimits: []agent.RateLimit{{Type: "five_hour", Status: "allowed", Utilization: &usage, OverageStatus: "unavailable"}},
	}
	s := composerScreen(t, 148, 72)
	w.providerDetails("claude")
	w.paint(s)
	text := screenText(s)
	for _, want := range []string{"d All fields", "claude-current", "Reported effort", "High", "Cache reads", "1895", "0.014725", "7.5 s", "200,000", "Five hours", "42%", "Configured model", "2 models"} {
		if !strings.Contains(text, want) {
			t.Errorf("overview missing %q", want)
		}
	}
	for _, private := range []string{"API time", "3.5.1", "Service tier", "Reported tools", "Overage status", "helper-family", "main-family", "Session", "Eligible Chat Mods"} {
		if strings.Contains(text, private) {
			t.Errorf("diagnostic %q in overview", private)
		}
	}
	typeText(w, "d")
	w.paint(s)
	text = screenText(s)
	for _, want := range []string{"d Overview", "claude-current", "Reported effort", "1895", "0.014725", "API time", "4.35 s", "3.5.1", "Service tier", "Read, Glob", "Overage status", "helper-family", "main-family", "Session", "Eligible Chat Mods"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing full detail %q", want)
		}
	}
	if len(w.updates) > 0 || w.busy != "" {
		t.Fatal("expanding details started a task")
	}
	typeText(w, "d")
	w.paint(s)
	if strings.Contains(screenText(s), "API time") {
		t.Fatal("could not collapse to overview")
	}
}

func TestProviderOverviewKeepsTurnAndRecipient(t *testing.T) {
	w := requestFixture(t, "codex")
	w.agents = append(w.agents, agent.Provider{ID: "ollama", Name: "Ollama", Path: "/bin/ollama"})
	reportedTurn(t, w, agent.Details{ProviderID: "codex", Model: "old-model", Version: "2.3.4"}, nil)
	reportedTurn(t, w, agent.Details{ProviderID: "codex", Model: "new-model", Version: "2.3.5"}, nil)
	w.parallel.session("ollama").details = agent.Details{ProviderID: "ollama", Model: "local-model", Architecture: "test-architecture"}
	w.draft.set("keep this")
	w.providerDetails("codex")
	s := composerScreen(t, 92, 52)
	typeText(w, "[d")
	w.paint(s)
	text := screenText(s)
	if !strings.Contains(text, "2.3.4") || strings.Contains(text, "2.3.5") || !strings.Contains(text, "d Overview") {
		t.Fatal("wrong detailed turn")
	}
	typeText(w, "d")
	w.paint(s)
	text = screenText(s)
	if !strings.Contains(text, "old-model") || strings.Contains(text, "2.3.4") {
		t.Fatal("turn lost while collapsing")
	}
	typeText(w, "d]")
	w.paint(s)
	if !strings.Contains(screenText(s), "2.3.5") {
		t.Fatal("newer turn lost detailed mode")
	}
	keyboard(w, tcell.KeyRight)
	w.paint(s)
	text = screenText(s)
	if !strings.Contains(text, "test-architecture") || strings.Contains(text, "2.3.5") {
		t.Fatal("wrong provider or mode")
	}
	keyboard(w, tcell.KeyEscape)
	w.providerDetails("ollama")
	w.paint(s)
	if strings.Contains(screenText(s), "test-architecture") || w.provider().ID != "codex" || w.draft.text() != "keep this" {
		t.Fatal("reopening should return to overview and preserve recipient and draft")
	}
}

func TestProviderOverviewCompactControls(t *testing.T) {
	w := requestFixture(t, "codex")
	w.agents = append(w.agents, agent.Provider{ID: "claude", Name: "Claude Code"})
	reportedTurn(t, w, agent.Details{ProviderID: "codex", Model: "old-model"}, nil)
	reportedTurn(t, w, agent.Details{ProviderID: "codex", Model: "new-model", Version: "1.2.3"}, nil)
	w.providerDetails("codex")
	s := composerScreen(t, 40, 14)
	for _, key := range []string{"d All", "d Overview"} {
		for cols := 40; cols <= 140; cols++ {
			hint := w.footer(cols)
			if width(hint) > cols-2 || !strings.Contains(hint, key) || !strings.Contains(hint, "Esc") || !strings.Contains(hint, "[") || !strings.Contains(hint, "v ") {
				t.Fatalf("incomplete footer at %d columns: %s", cols, hint)
			}
		}
		keyboard(w, tcell.KeyEnd)
		w.paint(s)
		if w.scroll == 0 {
			t.Fatal("not scrollable")
		}
		typeText(w, "d")
		w.paint(s)
		if w.scroll != 0 || !strings.Contains(screenText(s), "new-model") {
			t.Fatal("mode change left inspector at wrong position")
		}
	}
}

func TestProviderOverviewOmitsUnavailableCLIProbe(t *testing.T) {
	w := requestFixture(t, "claude")
	w.agents[0].Path = ""
	w.providerDetails("claude")
	s := composerScreen(t, 125, 34)
	for _, mode := range []string{"overview", "all fields"} {
		w.paint(s)
		if got := screenText(s); strings.Contains(got, "CLI version") || strings.Contains(got, "v CLI") {
			t.Errorf("unavailable CLI probe in %s", mode)
		}
		typeText(w, "d")
	}
}
