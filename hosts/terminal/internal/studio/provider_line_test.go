package studio

import (
	"context"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

func TestComposerShowsConfiguredProviderSettings(t *testing.T) {
	w := requestFixture(t, "codex")
	w.prefs.Models["codex"] = "Foo-Model-2.1"
	w.prefs.Efforts = map[string]string{"codex": "High", "claude": "Low"}
	w.details = agent.Details{ProviderID: "codex", Model: "previous-model"}
	w.zoom = true
	s := composerScreen(t, 102, 27)
	w.paint(s)
	text := screenText(s)
	if !strings.Contains(text, "Codex · Foo-Model-2.1 · High effort") || strings.Contains(text, "previous-model") {
		t.Fatal("configured line missing or confused with report")
	}
	w.prefs.Models["codex"] = "organization/really-long-model-with-distinctive-leaf-name-v2"
	s.SetSize(40, 14)
	w.paint(s)
	if got := screenText(s); !strings.Contains(got, "v2") || !strings.Contains(got, "Message") {
		t.Fatal("clipped model or composer", got)
	}
}
func TestAgentComposerShowsIndependentDefaults(t *testing.T) {
	w := requestFixture(t, "codex")
	w.agents = append(w.agents, agent.Provider{ID: "claude", Name: "Claude Code", Path: "/fixtures/claude"})
	w.prefs.Efforts = map[string]string{"codex": "Low", "claude": "High"}
	w.compareAgents()
	s := composerScreen(t, 160, 34)
	w.paint(s)
	text := screenText(s)
	for _, want := range []string{"Codex · CLI default · Low effort", "Claude Code · CLI default · High effort"} {
		if !strings.Contains(text, want) {
			t.Fatal("missing", want)
		}
	}
}

func TestProviderChromeRejectsPrivateLookingLabel(t *testing.T) {
	w := requestFixture(t, "codex")
	w.prefs.Models["codex"] = "sk-example-not-a-real-credential"
	s := composerScreen(t, 134, 39)
	w.paint(s)
	if strings.Contains(screenText(s), "sk-example") {
		t.Error("provider label leaked in workspace")
	}
	w.providerDetails("codex")
	w.paint(s)
	if strings.Contains(screenText(s), "sk-example") {
		t.Error("provider label leaked in details")
	}
}

func TestProviderChromeSettingsDoesNotExposePrivateLabel(t *testing.T) {
	w := requestFixture(t, "codex")
	w.prefs.Models["codex"] = "sk-example-not-a-real-credential"
	w.menuAt("Settings")
	for _, opt := range w.options() {
		if opt.label == "Model" && strings.Contains(opt.detail, "sk-example") {
			t.Fatal("private-looking label leaked in F5")
		}
	}
}

func TestProviderChromeFinishedComparisonHasNoStopAction(t *testing.T) {
	w := requestFixture(t, "codex")
	w.parallel.stream = func(_ context.Context, _ agent.Request, emit func(string)) error { emit("done"); return nil }
	keyboard(w, tcell.KeyCtrlK)
	typeText(w, "compare")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	finishSideRequests(t, w)
	s := composerScreen(t, 112, 22)
	w.paint(s)
	if !strings.Contains(screenText(s), "done") || strings.Contains(strings.ToLower(screenText(s)), "esc stop") {
		t.Fatal("idle pane still advertises cancellation", w.notice, w.menu)
	}
}
