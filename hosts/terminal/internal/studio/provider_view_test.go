package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProviderDetailsSeparatesReportedUsage(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex", Path: "/local/bin/codex"}, {ID: "claude", Name: "Claude Code", Path: "/local/bin/claude"}, {ID: "ollama", Name: "Ollama", Path: "/bin/ollama"}}
	w.prefs.Agent = "codex"
	w.prefs.Models["codex"] = "configured-model"
	input, zero := int64(1735), int64(0)
	w.details = agent.Details{ProviderID: "codex", Model: "actual-model", InputTokens: &input, CachedTokens: &zero}
	cost := 0.00425
	w.parallel.session("claude").details = agent.Details{ProviderID: "claude", Model: "side-model", CostUSD: &cost, Tools: []string{"Read", "Grep"}}
	screen := composerScreen(t, 110, 52)
	typeText(w, "/details")
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	text := screenText(screen)
	for _, part := range []string{"Codex", "configured-model", "actual-model", "1735", "Cached", "/local/bin/codex", "Read-only"} {
		if !strings.Contains(text, part) {
			t.Fatal("missing detail", part, w.menu, w.notice)
		}
	}
	keyboard(w, tcell.KeyRight)
	w.paint(screen)
	text = screenText(screen)
	if !strings.Contains(text, "Claude Code") || !strings.Contains(text, "side-model") || !strings.Contains(text, "0.00425") || strings.Contains(text, "actual-model") || w.provider().ID != "codex" {
		t.Fatal("misattributed usage", text)
	}
	keyboard(w, tcell.KeyRight)
	w.paint(screen)
	text = screenText(screen)
	if !strings.Contains(text, "Ollama") || strings.Contains(text, "0.00425") || !strings.Contains(text, "Not reported") {
		t.Fatal("missing data treatment", text)
	}
	screen.SetSize(40, 14)
	keyboard(w, tcell.KeyPgDn)
	w.paint(screen)
	if w.scroll == 0 || !strings.Contains(screenText(screen), "Esc") {
		t.Fatal("not navigable", screenText(screen))
	}
	keyboard(w, tcell.KeyEscape)
	if w.menu != "" || w.draft.text() != "" {
		t.Fatal("details did not close")
	}
}

func TestProviderVersionRequiresExplicitProbe(t *testing.T) {
	w := fixture(t)
	exe := filepath.Join(t.TempDir(), "codex")
	if err := os.WriteFile(exe, []byte("#!/bin/sh\n[ \"$1\" = --version ] || exit 3\nprintf 'codex-cli 1.2.3\\nsensitive\\n'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex", Path: exe}}
	w.prefs.Agent = "codex"
	typeText(w, "/details")
	keyboard(w, tcell.KeyEnter)
	if len(w.updates) > 0 {
		t.Fatal("opening details launched program")
	}
	typeText(w, "v")
	select {
	case u := <-w.updates:
		w.receive(u)
	case <-time.After(time.Second * 2):
		t.Fatal("version unavailable")
	}
	s := composerScreen(t, 104, 52)
	w.paint(s)
	if text := screenText(s); !strings.Contains(text, "1.2.3") || strings.Contains(text, "sensitive") {
		t.Fatal("missing version or leaked output", text)
	}
}

func TestDetailsRetainReportingAndRole(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.prefs.Agent = "claude"
	a := int64(5312)
	ratio := 0.42
	b := false
	w.details = agent.Details{ProviderID: "claude", Model: "reported-A", Models: []agent.ModelUsage{{Model: "model-B", WebSearches: &a}}, RateLimits: []agent.RateLimit{{Type: "five_hour", Status: "allowed", Utilization: &ratio, UsingOverage: &b}}}
	w.parallel.session("claude").details = agent.Details{ProviderID: "claude", Model: "reported-C"}
	w.pick("codex")
	typeText(w, "/details claude")
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 126, 64)
	w.paint(s)
	for _, part := range []string{"Main Chat", "Side pane", "reported-A", "model-B", "5312", "42%", "reported-C", "Overage", "No"} {
		if !strings.Contains(screenText(s), part) {
			t.Fatal("missing", part, w.notice)
		}
	}
}
func TestOfflineSwitchGuard(t *testing.T) {
	w := fixture(t)
	w.prefs.Agent = "codex"
	w.draft.set("unsent")
	w.pick("offline")
	s := composerScreen(t, 98, 27)
	w.paint(s)
	if !strings.Contains(screenText(s), "Offline") || strings.Contains(screenText(s), "Ollama") {
		t.Fatal("wrong confirmation")
	}
}

func TestDetailsWideAndSwitchBack(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	w.prefs.Agent = "claude"
	n := int64(15)
	usage := 0.07
	w.details = agent.Details{ProviderID: "claude", Model: "opus-test", InputTokens: &n, OutputTokens: &n, CachedTokens: &n, CacheWriteTokens: &n, ContextLimit: &n, Turns: &n, RateLimits: []agent.RateLimit{{Type: "seven_day", Status: "allowed", Utilization: &usage}}}
	typeText(w, "/details")
	keyboard(w, tcell.KeyEnter)
	s := composerScreen(t, 158, 25)
	w.paint(s)
	if text := screenText(s); !strings.Contains(text, "7%") || !strings.Contains(text, "Seven days") {
		t.Error("wasted wide space or noisy percentage")
	}
	keyboard(w, tcell.KeyEscape)
	w.pick("codex")
	w.pick("claude")
	typeText(w, "/details")
	keyboard(w, tcell.KeyEnter)
	s.SetSize(80, 48)
	w.paint(s)
	if !strings.Contains(screenText(s), "opus-test") {
		t.Fatal("lost prior report")
	}
}

func TestSingleModelReportAvoidsDuplicateTotals(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "claude", Name: "Claude Code"}}
	w.prefs.Agent = "claude"
	tokens, searches := int64(1735), int64(3)
	w.details = agent.Details{ProviderID: "claude", Model: "single-model", InputTokens: &tokens, Models: []agent.ModelUsage{{Model: "single-model", InputTokens: &tokens, WebSearches: &searches}}}
	typeText(w, "/details")
	keyboard(w, tcell.KeyEnter)
	screen := composerScreen(t, 158, 44)
	w.paint(screen)
	text := screenText(screen)
	if strings.Count(text, "1735") != 1 || !strings.Contains(text, "Web searches") {
		t.Fatal("duplicate total or missing unique model fields")
	}
	different := int64(902)
	w.details.Models[0].InputTokens = &different
	w.paint(screen)
	if !strings.Contains(screenText(screen), "902") {
		t.Fatal("discarded different model count")
	}
}

func TestCostHidesFloatingPointNoiseWithoutRoundingSmallSpendToZero(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "claude", Name: "Claude Code"}}
	w.prefs.Agent = "claude"
	typeText(w, "/details")
	keyboard(w, tcell.KeyEnter)
	screen := composerScreen(t, 128, 36)
	for _, check := range []struct {
		cost float64
		want string
	}{{0.027147400000000002, "0.0271474"}, {0.000000000054, "0.000000000054"}, {0, "0"}} {
		w.details = agent.Details{ProviderID: "claude", CostUSD: &check.cost}
		w.paint(screen)
		_, rest, ok := strings.Cut(screenText(screen), "Cost (USD)")
		if !ok || len(strings.Fields(rest)) == 0 || strings.Fields(rest)[0] != check.want {
			t.Fatal("wrong cost", check.cost)
		}
	}
}
