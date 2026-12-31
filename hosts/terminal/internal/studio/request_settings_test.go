package studio

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestRequestedSettingsSurviveLaunchAndProviderChanges(t *testing.T) {
	w := requestFixture(t, "claude")
	w.agents = []agent.Provider{activityProvider(t, "claude", `{"type":"system","subtype":"init","model":"returned-model"}`+"\n"+activityClaudeEvents)}
	w.prefs.Models["claude"] = "selected-1"
	w.prefs.Efforts = map[string]string{"claude": "Extra high"}
	w.send("First")
	w.prefs.Models["claude"] = "selected-2"
	w.prefs.Efforts["claude"] = "Low"
	w.providerDetails("claude")
	screen := composerScreen(t, 138, 48)
	check := func(parts ...string) {
		t.Helper()
		w.paint(screen)
		got := screenText(screen)
		for _, part := range parts {
			if !strings.Contains(got, part) {
				t.Errorf("Missing %q in provider details", part)
			}
		}
	}
	check("Running", "selected-1", "Extra high")
	finishChat(t, w, false)
	check("Complete", "selected-1", "Extra high", "returned-model")
	keyboard(w, tcell.KeyEscape)
	w.send("Second")
	w.prefs.Models["claude"] = "selected-3"
	w.prefs.Efforts["claude"] = "Default"
	finishChat(t, w, true)
	w.providerDetails("claude")
	check("Canceled", "selected-2", "Low")
	typeText(w, "[")
	check("selected-1", "Extra high", "returned-model")
	if strings.Contains(w.promptWithFiles("Later", nil), "selected-1") {
		t.Error("model leaked into later prompt")
	}
}

func TestRequestedSettingsFailedSideAndDefaults(t *testing.T) {
	w := requestFixture(t, "codex")
	w.prefs.Models["codex"] = "side-model"
	w.prefs.Efforts = map[string]string{"codex": "Minimal"}
	w.parallel.stream = func(context.Context, agent.Request, func(string)) error { return errors.New("no reply") }
	w.launchSide(w.provider(), sideRequest{text: "Test"})
	w.prefs.Models["codex"] = "current-model"
	w.prefs.Efforts["codex"] = "Low"
	w.providerDetails("codex")
	screen := composerScreen(t, 140, 50)
	for _, state := range []string{"Running", "Failed"} {
		if state == "Failed" {
			finishSideRequests(t, w)
		}
		w.paint(screen)
		for _, part := range []string{state, "side-model", "Minimal"} {
			if !strings.Contains(screenText(screen), part) {
				t.Errorf("Missing %q in %s side request", part, state)
			}
		}
	}
}

func TestRequestedSettingsLocalModelAndRedaction(t *testing.T) {
	w := requestFixture(t, "ollama")
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error { emit("ok"); return nil }
	t.Setenv("FERRO_TUI_OLLAMA_MODEL", "local:v3")
	w.launchSide(w.provider(), sideRequest{text: "Local"})
	t.Setenv("FERRO_TUI_OLLAMA_MODEL", "local:v4")
	finishSideRequests(t, w)
	w.providerDetails("ollama")
	screen := composerScreen(t, 138, 60)
	w.paint(screen)
	if got := screenText(screen); !strings.Contains(got, "local:v3") || strings.Contains(got, "Requested effort") {
		t.Error("missing original local model or unsupported effort")
	}
	w.prefs.Models["ollama"] = "sk-should-never-appear"
	w.launchSide(w.provider(), sideRequest{text: "Bad config"})
	finishSideRequests(t, w)
	w.paint(screen)
	if strings.Contains(screenText(screen), "sk-should-never-appear") {
		t.Error("invalid setting exposed")
	}
}

func TestUsageLineSeparatesCacheAndRoundsCost(t *testing.T) {
	w := requestFixture(t, "claude")
	in, out, cache, written, ms, cost := int64(12), int64(41), int64(40000), int64(520), int64(83212), 0.0406
	reportedTurn(t, w, agent.Details{ProviderID: "claude", Model: "test-model", InputTokens: &in, OutputTokens: &out, CachedTokens: &cache, CacheWriteTokens: &written, DurationMS: &ms, CostUSD: &cost}, nil)
	screen := composerScreen(t, 146, 38)
	w.paint(screen)
	got := screenText(screen)
	for _, s := range []string{"12 in", "41 out", "40k cache read", "520 written", "1m 23s", "$0.04"} {
		if !strings.Contains(got, s) {
			t.Error("missing Claude summary", s)
		}
	}
	for _, s := range []string{"$0.0406", "83.212 s"} {
		if strings.Contains(got, s) {
			t.Error("too much precision in Chat", s)
		}
	}
}

func TestUsageLineCodexCacheAndSmallCost(t *testing.T) {
	in, out, cache, ms, cost := int64(19200), int64(48), int64(16000), int64(3922), 0.0021
	r := &requestReport{state: requestComplete, details: agent.Details{ProviderID: "codex", InputTokens: &in, OutputTokens: &out, CachedTokens: &cache, DurationMS: &ms, CostUSD: &cost}}
	if got := r.summary(100); got != "19,200 in (16k cached) · 48 out · 3.9 s · <$0.01" {
		t.Error("unclear cached portion, time or cost", got)
	}
	if got := r.summary(20); got != "19,200 in · 48 out" {
		t.Error("narrow summary lost primary usage", got)
	}
	for cols := 1; cols < 95; cols++ {
		if got := r.summary(cols); width(got) > cols {
			t.Fatalf("%q overflows %d columns", got, cols)
		}
	}
	cost = 0
	if got := r.summary(96); !strings.Contains(got, "$0.00") {
		t.Error("reported zero lost", got)
	}
	ms = 59996
	if got := r.summary(96); !strings.Contains(got, "1m 0s") {
		t.Error("minute boundary", got)
	}
}

func TestUsageLineKeepsMessageScope(t *testing.T) {
	read := int64(210)
	r := &requestReport{state: requestComplete, details: agent.Details{ProviderID: "claude", Model: "an-extremely-long-model-name-v3", CachedTokens: &read, MessageUsage: true}}
	got := r.summary(36)
	if !strings.Contains(got, "Message") || !strings.Contains(got, "210 cache read") {
		t.Error("missing message-scoped cache", got)
	}
	for cols := 1; cols < 50; cols++ {
		got = r.summary(cols)
		if strings.Contains(got, "210") && !strings.Contains(got, "Message") {
			t.Fatalf("message misreported as full request at width %d", cols)
		}
	}
}

func TestUsageLineIdentifiesStandaloneCacheWrites(t *testing.T) {
	read, written := int64(8234), int64(7)
	r := &requestReport{state: requestComplete, details: agent.Details{ProviderID: "claude", CacheWriteTokens: &written}}
	if got := r.summary(80); got != "7 cache writes" {
		t.Error("missing write scope without reads", got)
	}
	r.details.CachedTokens = &read
	if got := r.summary(14); got != "7 cache writes" {
		t.Error("missing write scope after narrow read collapse", got)
	}
}

func TestUsageLineNeverRoundsCodexCacheAboveInput(t *testing.T) {
	total, cache := int64(10075), int64(10074)
	r := &requestReport{state: requestComplete, details: agent.Details{ProviderID: "codex", InputTokens: &total, CachedTokens: &cache}}
	if got := r.summary(80); got != "10,075 in (10,074 cached)" {
		t.Error("cache amount exceeds reported input", got)
	}
}
