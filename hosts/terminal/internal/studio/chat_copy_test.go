package studio

import (
	"github.com/gdamore/tcell/v2"
	"strings"
	"testing"
)

const copyExample = "A long reply with **bold** words that wrap in a narrow pane.\n\n~~~go\nfmt.Println(42)\n~~~\n\n```ferro\n\tvalue + 2\n```"

func TestCopyCodePickerIsLocal(t *testing.T) {
	w := fixture(t)
	w.history = []turn{{who: "You", body: "code?"}, {who: "Codex", body: copyExample}}
	typeText(w, "/copy code")
	keyboard(w, tcell.KeyEnter)
	if w.menu != "Copy code block" || len(w.options()) != 2 || w.busy != "" {
		t.Fatal("did not open a local choice", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != "" || w.menu != "" {
		t.Fatal("did not exit picker")
	}
	typeText(w, "/copy code 3")
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.notice, "two blocks") && !strings.Contains(w.notice, "2 blocks") || w.draft.text() != "/copy code 3" {
		t.Fatal("bad index discarded", w.notice)
	}
}

func TestCopyFromOriginalMarkdown(t *testing.T) {
	w := fixture(t)
	var got []string
	w.clipboard = func(value string) (string, error) { got = append(got, value); return "Copied", nil }
	w.history = []turn{{who: "Codex", body: copyExample}, {who: "You", body: "secret draft"}, {who: "Codex", body: "partial", incomplete: true}}
	s := composerScreen(t, 40, 14)
	w.paint(s)
	typeText(w, "/copy code")
	keyboard(w, tcell.KeyEnter)
	if len(got) > 0 {
		t.Fatal("wrote without selection")
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	if len(got) != 1 || got[0] != "\tvalue + 2\n" {
		t.Fatal(got)
	}
	typeText(w, "/copy")
	keyboard(w, tcell.KeyEnter)
	if len(got) != 2 || got[1] != copyExample || w.notice != "Copied" {
		t.Fatal("changed answer")
	}
	w.parallel.session("claude").history = []turn{{who: "Claude Code", body: "reply"}}
	if !w.copyAnswer("claude", "") || got[2] != "reply" {
		t.Fatal("crossed panes")
	}
	w.clipboard = nil
	if w.copyAnswer("", "") || !strings.Contains(w.notice, "unavailable") {
		t.Fatal(w.notice)
	}
}
