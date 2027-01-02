package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

func builtinBody(t *testing.T, draw func(painter, rect, *node, bool), n *node, rows int) string {
	t.Helper()
	screen := composerScreen(t, 72, rows)
	draw(painter{screen, defaults().palette(), 72, rows}, rect{0, 0, 72, rows}, n, true)
	screen.Show()
	return screenText(screen)
}

func TestBuiltinProject(t *testing.T) {
	w := &workspace{files: []string{"a.ferro", "b.ferro"}, file: 1, source: "following"}
	if got := builtinBody(t, w.paintFiles, &node{Pane: "files"}, 8); !strings.Contains(got, "▌ b.ferro") {
		t.Fatal(got)
	}
	n := &node{Pane: "source"}
	state := n.local()
	state.pinned, state.text, state.reveal, state.line = "a.ferro", "1\n2\n3\n4\n5\n6\npinned", true, 7
	if got := builtinBody(t, w.paintSource, n, 4); !strings.Contains(got, "pinned") || strings.Contains(got, "following") || state.reveal || state.anchor != 3 {
		t.Fatal(got, state)
	}
	w.files = w.files[1:]
	if got := builtinBody(t, w.paintSource, n, 4); !strings.Contains(got, "File is missing") || strings.Contains(got, "pinned") {
		t.Fatal(got)
	}
	w.files = nil
	if got := builtinBody(t, w.paintFiles, &node{Pane: "files"}, 4); !strings.Contains(got, "No Ferro files") {
		t.Fatal(got)
	}
}

func TestBuiltinStatus(t *testing.T) {
	w := &workspace{dir: "/projects/summary", files: []string{"main.ferro"}, commands: []runner.Command{
		{ID: "check", Program: "ferro"}, {ID: "build", Program: "ferro"},
		{ID: "extra", Program: "extra"}, {Risk: "private", Program: "hidden"}, {Risk: "mod", Program: "custom"},
	}, ready: map[string]bool{"check": true}}
	n := &node{Pane: "status"}
	got := builtinBody(t, w.paintStatus, n, 15)
	for _, word := range []string{"summary", "Offline", "Tools  1 / 2", "✓ ferro", "– extra", "Run ferro-tui setup"} {
		if !strings.Contains(got, word) {
			t.Fatalf("missing %q: %s", word, got)
		}
	}
	if strings.Contains(got, "hidden") || strings.Contains(got, "custom") || strings.Contains(builtinBody(t, w.paintStatus, n, 7), "✓ ferro") {
		t.Fatal(got)
	}
}

func TestBuiltinReview(t *testing.T) {
	w := &workspace{commands: spec.Actions, proposal: proposal{kind: "ferro-action", body: "check"}}
	n := &node{Pane: "review"}
	if got := builtinBody(t, w.paintReview, n, 10); !strings.Contains(got, "Check project") || w.confirm != nil || w.proposal.body != "check" {
		t.Fatal(got)
	}
	w.proposal = proposal{kind: "ferro-ui", body: `{"split":"row","ratio":40,"a":{"pane":"files"},"b":{"pane":"source"}}`}
	got := builtinBody(t, w.paintReview, n, 10)
	for _, word := range []string{"Side by side · 40 / 60", "Ferro files", "Source"} {
		if !strings.Contains(got, word) {
			t.Fatal(got)
		}
	}
}

func TestBuiltinAgent(t *testing.T) {
	w := &workspace{layout: node{Pane: "agent", Agent: "codex"}}
	s := w.parallel.session("codex")
	s.shared.context = contextItem{label: "Selection", body: "private attachment"}
	w.parallel.session("claude").history = []turn{{who: "Claude", body: "unrelated thread"}}
	got := builtinBody(t, w.paintAgent, &w.layout, 14)
	if !strings.Contains(got, "Ask Codex for another perspective.") || !strings.Contains(got, "Selection") || strings.Contains(got, "private attachment") || strings.Contains(got, "unrelated thread") {
		t.Fatal(got)
	}
	s.shared.context.label = ""
	if got := builtinBody(t, w.paintAgent, &w.layout, 14); !strings.Contains(got, "Esc to detach") {
		t.Fatal(got)
	}
	s.shared.context.label = "Selection"
	s.request.text = "Pending question"
	s.cancel = func() { t.Fatal("render cancelled request") }
	s.live.WriteString("Partial response")
	got = builtinBody(t, w.paintAgent, &w.layout, 14)
	if !strings.Contains(got, "Pending question") || !strings.Contains(got, "Partial response") || strings.Contains(got, "Selection") {
		t.Fatal(got)
	}
}
