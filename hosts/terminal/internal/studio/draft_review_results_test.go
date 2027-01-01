package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestDraftReviewResults(t *testing.T) {
	w := fixture(t)
	r := draftReviewResults{recipients: []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}}
	draw := func(cols int) string {
		s := composerScreen(t, cols, 14)
		r.draw(w, painter{s, defaults().palette(), cols, 14})
		s.Show()
		text := screenText(s)
		if strings.Contains(text, "private") || strings.Contains(text, "**") {
			t.Fatal("exposed history, request or raw Markdown", text)
		}
		return text
	}
	key := func(k tcell.Key) bool { return r.key(w, tcell.NewEventKey(k, 0, 0)) }
	first, second := w.parallel.session("codex"), w.parallel.session("claude")
	first.history = []turn{{who: "You", body: "private prompt"}, {who: "Codex", body: "private old answer"}}
	first.start = len(first.history)
	second.history = []turn{{who: "You", body: "private brief"}, {who: "Claude Code", body: "**Findings**\n\n" + strings.Repeat("- Inspect changes\n", 24) + "\nFinal check"}}
	stops := 0
	first.cancel = func() { stops++ }
	first.live.WriteString("**Checking** the brief")
	text := draw(40)
	for _, want := range []string{"Codex", "Checking", "Tab", "Stop"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in %s", want, text)
		}
	}
	if key(tcell.KeyTab) || r.selected != 1 {
		t.Fatal("Tab did not switch reviews")
	}
	text = draw(100)
	if !strings.Contains(text, "Claude Code") || !strings.Contains(text, "Findings") || strings.Contains(text, "Checking") || strings.Contains(text, "Stop") {
		t.Fatal("wrong completed review", text)
	}
	key(tcell.KeyDown)
	if r.scroll != 1 {
		t.Fatal("down")
	}
	key(tcell.KeyUp)
	if r.scroll != 0 {
		t.Fatal("up")
	}
	key(tcell.KeyPgDn)
	if r.scroll <= 1 {
		t.Fatal("page down")
	}
	key(tcell.KeyPgUp)
	if r.scroll != 0 {
		t.Fatal("page up")
	}
	for range 4 {
		key(tcell.KeyPgDn)
	}
	if !strings.Contains(draw(40), "Final check") {
		t.Fatal("last line unreachable")
	}
	if key(tcell.KeyEscape) || w.notice == "" {
		t.Fatal("escaped active sibling")
	}
	key(tcell.KeyCtrlC)
	if stops != 0 {
		t.Fatal("stopped a different recipient")
	}
	key(tcell.KeyTab)
	if r.scroll != 0 || r.selected != 0 {
		t.Fatal("switch did not wrap and reset scroll")
	}
	if key(tcell.KeyCtrlC) || stops != 1 || !first.stopped {
		t.Fatal("stop must cancel selected review only")
	}
	first.cancel = nil
	first.live.Reset()
	if text := draw(40); !strings.Contains(text, "Esc") {
		t.Fatal("missing idle exit", text)
	}
	if !key(tcell.KeyEscape) {
		t.Fatal("could not leave idle reviews")
	}
}

func TestDraftReviewResultsNeverShowPreviousReply(t *testing.T) {
	w := fixture(t)
	r := draftReviewResults{recipients: []agent.Provider{{ID: "codex", Name: "Codex"}}}
	session := w.parallel.session("codex")
	session.history = []turn{{who: "Codex", body: "private prior reply"}}
	session.start = len(session.history)
	s := composerScreen(t, 40, 14)
	r.draw(w, painter{s, defaults().palette(), 40, 14})
	s.Show()
	if text := screenText(s); strings.Contains(text, "private") || strings.Contains(text, "Tab") || !strings.Contains(text, "Codex") {
		t.Fatal("unexpected empty result", text)
	}
}
