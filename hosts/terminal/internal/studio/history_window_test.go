package studio

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
)

func TestContextBudgetKeepsNewestExcerptAndMarksOmissions(t *testing.T) {
	body := "reply opening " + strings.Repeat("界", 13001) + " useful ending"
	previous := []turn{{who: "You", body: "older hidden prompt"}, {who: "Codex", body: body}, {who: "You", body: "failed exchange", incomplete: true}, {who: "Codex", body: "partial reply", incomplete: true}}
	w := fixture(t)
	w.history = previous
	request := w.prompt("new question")
	base := fixture(t).prompt("new question")
	for _, part := range []string{"reply opening", "[excerpt omitted]", "useful ending", "new question"} {
		if !strings.Contains(request, part) {
			t.Errorf("missing %q", part)
		}
	}
	if !utf8.ValidString(request) || len(request)-len(base) > 32000 || strings.Contains(request, "partial reply") || strings.Contains(request, "failed exchange") || strings.Contains(request, "older hidden prompt") {
		t.Error("invalid, excessive or stale context")
	}
	if w.history[1].body != body {
		t.Error("changed visible reply")
	}
	w.layout = node{Pane: "chat"}
	screen := composerScreen(t, 93, 22)
	w.paint(screen)
	if shown := screenText(screen); !strings.Contains(shown, "1 earlier message omitted") || !strings.Contains(shown, "1 shortened") {
		t.Error("missing visible omission and excerpt counts")
	}
	req := sideRequest{text: "next"}
	if side := req.prompt(previous); !strings.Contains(side, "useful ending") || strings.Contains(side, "partial reply") {
		t.Error("side request lost excerpt or included failed reply")
	}
	req.isolated = true
	if strings.Contains(req.prompt(previous), "reply opening") {
		t.Error("sent prior history in a new comparison")
	}
}

func TestSideContextBudgetRespectsComparisonBoundary(t *testing.T) {
	p := comparison(t)
	s := p.parallel.session("codex")
	s.history = []turn{{who: "You", body: "isolated question"}, {who: "Codex", body: strings.Repeat("outside ", 4500)}, {who: "You", body: "earlier question"}, {who: "Codex", body: strings.Repeat("inside ", 4800)}}
	s.start = 2
	p.paint(p.screen)
	if shown := screenText(p.screen); !strings.Contains(shown, "1 shortened") || strings.Contains(shown, "3 earlier") {
		t.Error("comparison context indicator crossed scope or absent")
	}
	s.start = 4
	p.paint(p.screen)
	if strings.Contains(screenText(p.screen), "shortened") {
		t.Fatal("visible prior history counted in isolated prompt")
	}
}

func TestContextBudgetIndicatesEvictedMessages(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "chat"}
	scriptedChat(t, w, "new answer", false)
	for i := range 15 {
		w.history = append(w.history, turn{who: "You", body: fmt.Sprintf("request %d", i)}, turn{who: "Codex", body: "reply"})
	}
	typeText(w, "another")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	screen := composerScreen(t, 80, 20)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "2 earlier messages omitted") {
		t.Error("silent eviction after 15 complete exchanges")
	}
	typeText(w, "/new")
	keyboard(w, tcell.KeyEnter)
	w.paint(screen)
	if strings.Contains(screenText(screen), "omitted") {
		t.Fatal("new conversation inherited budget")
	}
}

func TestJumpLatestWithoutCancelingStream(t *testing.T) {
	for _, side := range []bool{false, true} {
		t.Run(fmt.Sprintf("side=%t", side), func(t *testing.T) {
			w := fixture(t)
			w.layout = node{Pane: "chat"}
			screen := composerScreen(t, 80, 19)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			stream := &w.live
			if side {
				w.layout = node{Pane: "agent", Agent: "codex"}
				s := w.parallel.session("codex")
				s.cancel = cancel
				s.request.text = "show results"
				stream = &s.live
			} else {
				w.history = []turn{{who: "You", body: "show results"}}
				w.cancel = cancel
			}
			for i := range 60 {
				fmt.Fprintf(stream, "row%02d sample\n", i)
			}
			w.paint(screen)
			keyboard(w, tcell.KeyPgUp)
			w.paint(screen)
			first := func() string {
				shown := screenText(screen)
				n := strings.Index(shown, "row")
				if n < 0 {
					t.Fatal("missing transcript")
				}
				return shown[n : n+5]
			}
			before := first()
			if strings.Contains(screenText(screen), "New output below") {
				t.Error("false unread indicator")
			}
			stream.WriteString(strings.Repeat("new output\n", 12) + "last answer")
			w.paint(screen)
			if before != first() || !strings.Contains(screenText(screen), "New output below") {
				t.Error("lost position or new output cue")
			}
			screen.SetSize(40, 14)
			w.paint(screen)
			if !strings.Contains(screenText(screen), "Ctrl+End") {
				t.Error("lost jump cue at 40 columns")
			}
			w.key(tcell.NewEventKey(tcell.KeyEnd, 0, tcell.ModCtrl))
			w.paint(screen)
			if !strings.Contains(screenText(screen), "last answer") || ctx.Err() != nil || strings.Contains(screenText(screen), "New output below") {
				t.Error("jump stopped stream or missed tail")
			}
			keyboard(w, tcell.KeyPgUp)
			w.paint(screen)
			keyboard(w, tcell.KeyCtrlP)
			typeText(w, "jump to latest")
			keyboard(w, tcell.KeyEnter)
			w.paint(screen)
			if !strings.Contains(screenText(screen), "last answer") || w.menu != "" || ctx.Err() != nil {
				t.Fatal("missing palette fallback")
			}
		})
	}
}

func TestChatSendFollowsLatest(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "chat"}
	scriptedChat(t, w, "answer at tail", false)
	w.history = []turn{{who: "You", body: "old question"}, {who: "Codex", body: strings.Repeat("old line\n", 46)}}
	screen := composerScreen(t, 78, 17)
	w.paint(screen)
	keyboard(w, tcell.KeyPgUp)
	w.paint(screen)
	typeText(w, "new question")
	keyboard(w, tcell.KeyEnter)
	finishChat(t, w, false)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "answer at tail") {
		t.Fatal("send stayed scrolled up")
	}
}

func TestSideEvictionPreservesReadingPositionAndBudget(t *testing.T) {
	p := comparison(t)
	s := p.parallel.session("codex")
	for i := range 15 {
		s.history = append(s.history, turn{who: "You", body: fmt.Sprintf("question %02d", i)}, turn{who: "Codex", body: fmt.Sprintf("answer %02d", i)})
	}
	s.cancel = func() {}
	s.request.text = "one more"
	s.live.WriteString("reply 16")
	p.paint(p.screen)
	keyboard(p.workspace, tcell.KeyPgUp)
	p.paint(p.screen)
	first := func() string {
		text := screenText(p.screen)
		start := strings.Index(text, "question ")
		if start < 0 {
			t.Fatal("no visible question")
		}
		return text[start : start+11]
	}
	before := first()
	p.parallel.receive(agentEvent{id: "codex", done: true})
	p.paint(p.screen)
	if got := first(); got != before {
		t.Errorf("completion moved reader from %s to %s", before, got)
	}
	if !strings.Contains(screenText(p.screen), "2 earlier messages omitted") {
		t.Error("missing side eviction notice")
	}
	typeText(p.workspace, "/new")
	keyboard(p.workspace, tcell.KeyEnter)
	p.paint(p.screen)
	if strings.Contains(screenText(p.screen), "omitted") {
		t.Error("new side conversation retained old context notice")
	}
}

func TestTranscriptCueYieldsToPageDownAndPlainEnd(t *testing.T) {
	w := fixture(t)
	w.layout = node{Pane: "chat"}
	w.history = []turn{{who: "You", body: "question"}, {who: "Codex", body: strings.Repeat("earlier\n", 32) + "latest reply"}}
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	keyboard(w, tcell.KeyPgUp)
	typeText(w, "still editing")
	keyboard(w, tcell.KeyHome)
	keyboard(w, tcell.KeyEnd)
	w.paint(screen)
	if strings.Contains(screenText(screen), "latest reply") || w.draft.pos != len("still editing") {
		t.Error("ordinary End should edit draft")
	}
	keyboard(w, tcell.KeyPgDn)
	w.paint(screen)
	if !strings.Contains(screenText(screen), "latest reply") || strings.Contains(screenText(screen), "Ctrl+End") {
		t.Error("jump cue trapped page scroll")
	}
}
