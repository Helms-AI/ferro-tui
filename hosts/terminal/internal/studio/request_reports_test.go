package studio

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func requestFixture(t *testing.T, id string) *workspace {
	t.Helper()
	w := fixture(t)
	w.agents = []agent.Provider{{ID: id, Name: agentLabel(id), Path: "/fixtures/" + id}}
	w.prefs.Agent = id
	return w
}
func reportedTurn(t *testing.T, w *workspace, d agent.Details, err error) {
	t.Helper()
	w.history = append(w.history, turn{who: "You", body: "hello"})
	w.chat.ctx = w.begin(w.agentName())
	w.chat.inFlight = &chatAttempt{draft: "hello"}
	w.receive(update{providerProgress: &agentProgress{details: d}})
	w.receive(update{chunk: "reply"})
	w.receive(update{done: true, err: err})
}
func TestRequestReportsRetainUsageLocally(t *testing.T) {
	w := requestFixture(t, "codex")
	n, zero, ms := int64(12480), int64(0), int64(8400)
	reportedTurn(t, w, agent.Details{ProviderID: "codex", Model: "first-model", InputTokens: &n, OutputTokens: &zero, CachedTokens: &zero, DurationMS: &ms}, nil)
	reportedTurn(t, w, agent.Details{ProviderID: "codex", Model: "second-model", InputTokens: &zero}, nil)
	s := composerScreen(t, 144, 38)
	w.paint(s)
	text := screenText(s)
	for _, part := range []string{"first-model", "12,480 in", "0 out", "8.4 s", "second-model"} {
		if !strings.Contains(text, part) {
			t.Errorf("missing summary %q", part)
		}
	}
	if strings.Contains(w.promptWithFiles("follow-up", nil), "first-model") {
		t.Fatal("metadata leaked into request")
	}
	w.saveConversation("private")
	typeText(w, "y")
	files, _ := filepath.Glob(filepath.Join(w.config, "conversations", "*", "*.json"))
	if len(files) != 1 {
		t.Fatal(w.notice)
	}
	data, err := os.ReadFile(files[0])
	if err != nil || strings.Contains(string(data), "first-model") {
		t.Fatal("saved metrics", err)
	}
	s.SetSize(80, 24)
	typeText(w, "/details")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "[")
	w.paint(s)
	text = screenText(s)
	for _, part := range []string{"first-model", "12,480", "8.4 s", "Cached in input", "Complete"} {
		if !strings.Contains(text, part) {
			t.Fatalf("missing prior report %q", part)
		}
	}
	if strings.Index(text, "Configured model") >= 0 && strings.Index(text, "Configured model") < strings.Index(text, "first-model") {
		t.Fatal("usage below settings")
	}
	typeText(w, "]")
	w.paint(s)
	if !strings.Contains(screenText(s), "second-model") {
		t.Fatal("no way back")
	}
}

func TestCanceledReportAndSidePaneStatus(t *testing.T) {
	w := requestFixture(t, "claude")
	n := int64(82)
	d := agent.Details{ProviderID: "claude", Model: "partial-model", InputTokens: &n, MessageUsage: true}
	reportedTurn(t, w, d, context.Canceled)
	side := w.parallel.session("claude")
	_, side.cancel = context.WithCancel(context.Background())
	side.request = sideRequest{text: "ask"}
	side.started = time.Now()
	w.parallel.receive(agentEvent{id: "claude", progress: &agentProgress{details: agent.Details{ProviderID: "claude", Model: "side-model", CachedTokens: &n}}})
	w.providerDetails("claude")
	s := composerScreen(t, 130, 45)
	w.paint(s)
	for _, part := range []string{"Canceled", "Running", "Message usage", "Cache reads", "side-model", "partial-model"} {
		if !strings.Contains(screenText(s), part) {
			t.Fatalf("missing status %q", part)
		}
	}
	w.parallel.receive(agentEvent{id: "claude", done: true, err: errors.New("failed")})
	w.paint(s)
	if !strings.Contains(screenText(s), "Failed") {
		t.Fatal("side report still running")
	}
}

func TestRateNoticeSurvivesNewTurnAndClears(t *testing.T) {
	w := requestFixture(t, "claude")
	reset := time.Now().Add(time.Hour).Unix()
	limit := agent.RateLimit{Type: "five_hour", Status: "allowed_warning", ResetsAt: &reset}
	reportedTurn(t, w, agent.Details{ProviderID: "claude", RateLimits: []agent.RateLimit{limit}}, nil)
	s := composerScreen(t, 118, 29)
	w.paint(s)
	if !strings.Contains(screenText(s), "Near limit") || !strings.Contains(screenText(s), time.Unix(reset, 0).Format("15:04")) {
		t.Fatal("warning missing")
	}
	reportedTurn(t, w, agent.Details{ProviderID: "claude"}, nil)
	w.paint(s)
	if !strings.Contains(screenText(s), "Near limit") {
		t.Fatal("warning lost")
	}
	limit.Status = "allowed"
	reportedTurn(t, w, agent.Details{ProviderID: "claude", RateLimits: []agent.RateLimit{limit}}, nil)
	w.paint(s)
	if strings.Contains(screenText(s), "Near limit") {
		t.Fatal("stale warning")
	}
}

func TestLatestRateObservationWinsAcrossPanes(t *testing.T) {
	w := requestFixture(t, "claude")
	events := "{\"type\":\"rate_limit_event\",\"rate_limit_info\":{\"status\":\"allowed_warning\",\"rateLimitType\":\"five_hour\"}}\n" + activityClaudeEvents
	w.agents = []agent.Provider{activityProvider(t, "claude", events)}
	w.send("Hi")
	finishChat(t, w, false)
	s := composerScreen(t, 126, 30)
	w.paint(s)
	if !strings.Contains(screenText(s), "Near limit") {
		t.Fatal("fixture has no warning")
	}
	w.parallel.limits.observe(agent.Details{ProviderID: "claude", RateLimits: []agent.RateLimit{{Type: "five_hour", Status: "allowed"}}}, time.Now())
	w.inspector.limits.observe(w.details, time.Now().Add(time.Minute))
	w.paint(s)
	if strings.Contains(screenText(s), "Near limit") {
		t.Fatal("stale cumulative snapshot revived warning")
	}
}
func TestModelPickerOffersAllReportedModelIDs(t *testing.T) {
	w := requestFixture(t, "claude")
	w.details = agent.Details{ProviderID: "claude", Model: "claude-example[1m]", Models: []agent.ModelUsage{{Model: "claude-example[1m]"}, {Model: "claude-smaller"}}}
	typeText(w, "/model")
	keyboard(w, tcell.KeyEnter)
	found := map[string]int{}
	for _, o := range w.options() {
		found[o.label]++
	}
	if found["claude-example[1m]"] != 1 || found["claude-smaller"] != 1 {
		t.Fatal("model list", found)
	}
}

func TestCacheOnlyUsageAndMismatchedProgress(t *testing.T) {
	w := requestFixture(t, "claude")
	n := int64(1250)
	w.details = agent.Details{ProviderID: "claude", Model: "right-provider", CachedTokens: &n}
	w.chat.ctx = context.Background()
	w.providerDetails("claude")
	s := composerScreen(t, 144, 48)
	w.paint(s)
	if strings.Contains(screenText(s), "Not reported") {
		t.Error("cache-only metrics marked missing")
	}
	w.receive(update{providerProgress: &agentProgress{details: agent.Details{ProviderID: "codex", Model: "other-provider"}}})
	w.paint(s)
	if strings.Contains(screenText(s), "other-provider") {
		t.Error("accepted mismatched event")
	}
}
