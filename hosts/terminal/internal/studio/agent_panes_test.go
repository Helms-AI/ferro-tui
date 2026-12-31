package studio

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func comparison(t *testing.T) *pointerTest {
	t.Helper()
	p := newPointerTest(t, "Chat")
	p.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
	keyboard(p.workspace, tcell.KeyF8)
	if p.menu != "Agents" {
		t.Fatal("missing agent switcher", p.menu)
	}
	keyboard(p.workspace, tcell.KeyEnter)
	p.paint(p.screen)
	if len(p.frame.panes) != 2 || p.active().Pane != "agent" || !strings.Contains(screenText(p.screen), "Claude Code") {
		t.Fatal("missing comparison view")
	}
	return p
}
func TestCompareDrafts(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	typeText(w, "Only left")
	keyboard(w, tcell.KeyTab)
	typeText(w, "Only right")
	p.paint(p.screen)
	shown := screenText(p.screen)
	if strings.Count(shown, "Only left") != 1 || strings.Count(shown, "Only right") != 1 {
		t.Fatal("shared drafts")
	}
	w.saveAs("Agents1")
	cfg, err := loadSettings(p.config)
	if err != nil || cfg.Layouts["Agents1"].A == nil || cfg.Layouts["Agents1"].A.Pane != "agent" {
		t.Fatal("cannot reopen agent view", err)
	}
}
func TestCompareOffline(t *testing.T) {
	w := fixture(t)
	w.agents = nil
	keyboard(w, tcell.KeyF8)
	if !strings.Contains(w.notice, "No installed") {
		t.Fatal("no offline cue", w.notice)
	}
}
func TestCompareCannotBeChosenByGeneratedPanel(t *testing.T) {
	if _, err := decodeLayout(`{"pane":"agent","agent":"codex"}`); err == nil {
		t.Fatal("generated layout selected a provider")
	}
}

func TestConcurrentAgents(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	defer w.parallel.stop()
	requests := make(chan agent.Request, 2)
	release := make(chan struct{})
	w.parallel.stream = func(ctx context.Context, req agent.Request, emit func(string)) error {
		requests <- req
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-release:
		}
		emit("other answer: " + req.Provider.ID + "\n```ferro-action\ncheck\n```")
		return nil
	}
	typeText(w, "left question")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyTab)
	typeText(w, "right question")
	keyboard(w, tcell.KeyEnter)
	for range 2 {
		select {
		case req := <-requests:
			if strings.Contains(req.Prompt, "left question") != (req.Provider.ID == "codex") || strings.Contains(req.Prompt, "right question") != (req.Provider.ID == "claude") {
				t.Fatal("cross-agent prompt")
			}
		case <-time.After(2 * time.Second):
			t.Fatal("requests not concurrent")
		}
	}
	keyboard(w, tcell.KeyEscape)
	close(release)
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for w.parallel.busy() {
		select {
		case evt := <-w.parallel.events:
			w.parallel.receive(evt)
		case <-timer.C:
			t.Fatal("stuck agent")
		}
	}
	p.paint(p.screen)
	shown := screenText(p.screen)
	if !strings.Contains(shown, "other answer: codex") || strings.Contains(shown, "other answer: claude") || !strings.Contains(shown, "Canceled") || w.proposal.kind != "" || len(w.history) != 0 {
		t.Fatal("response, approval, or cancellation crossed conversations")
	}
}

func TestAgentLayoutForThreeProviders(t *testing.T) {
	p := comparison(t)
	p.agents = append(p.agents, agent.Provider{ID: "ollama", Name: "Ollama"})
	p.screen.SetSize(145, 24)
	p.paint(p.screen)
	p.compareAgents()
	p.paint(p.screen)
	if len(p.frame.panes) != 3 {
		t.Fatal("three providers fit as two columns with one stacked pair")
	}
}

func TestSideAgentNeverDetachesPrimaryOrCancelsTool(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.attachment = "private chat"
	w.attachmentName = "a"
	keyboard(w, tcell.KeyEscape)
	if w.attachment == "" {
		t.Fatal("Escape in separate thread cleared main attachment")
	}
	stopped := false
	w.cancel = func() { stopped = true }
	keyboard(w, tcell.KeyEscape)
	if stopped {
		t.Fatal("Escape canceled unrelated task")
	}
}

func TestOpenAgentBesideFromCommands(t *testing.T) {
	p := comparison(t)
	w := p.workspace
	w.open("Chat")
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "Open agent panes")
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if w.active().Agent != "codex" || len(w.layout.leaves()) != 3 || w.name != "Chat" {
		t.Fatal("agent not added in place")
	}
}

func TestExpandedHeaderNavigation(t *testing.T) {
	p := comparison(t)
	for _, target := range []struct{ label, menu string }{{"F6 Review", "Review"}, {"F7 Runs", "Runs"}, {"F8 Agents", "Agents"}, {"F2 Chat", ""}} {
		top := strings.Split(screenText(p.screen), "\n")[0]
		left, _, found := strings.Cut(top, target.label)
		if !found {
			t.Fatalf("missing %s", target.label)
		}
		p.at(width(left)+2, 0, tcell.Button1)
		p.at(width(left)+2, 0, tcell.ButtonNone)
		if p.menu != target.menu {
			t.Fatalf("click %s yielded %s", target.label, p.menu)
		}
	}
}
func TestShortcutsNoDuplicateControls(t *testing.T) {
	if strings.Count(shortcuts, "/undo") != 1 || strings.Count(shortcuts, "F7 ") != 1 {
		t.Fatal("duplicate control in shortcuts")
	}
}
