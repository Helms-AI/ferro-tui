package studio

import (
	"github.com/gdamore/tcell/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLayoutDependencyReview(t *testing.T) {
	w := newPointerTest(t, "Chat").workspace
	n := node{Split: "row", Ratio: 60, A: &node{Pane: "mod", Mod: "missing-monitor"}, B: &node{Pane: "agent", Agent: "claude"}}
	w.agents = nil
	data, err := encodeLayoutDocument("Agent room", n)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(w.dir, "team.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	w.draft.set("Import layout team.json")
	w.submit()
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "Claude Code") || !strings.Contains(w.question, "missing-monitor") {
		t.Fatal("missing dependency report", w.question)
	}
	typeText(w, "y")
	before := w.name
	w.attachment = "private context"
	w.notice = "private notice"
	const prompt = "Inspect layout Agent room"
	w.draft.set(prompt)
	w.submit()
	if !w.localDashboardRequest(prompt) || w.menu != "Layout check" || w.confirm != nil || w.busy != "" {
		t.Fatal("not local", w.notice)
	}
	screen := composerScreen(t, 40, 14)
	w.paint(screen)
	shown := screenText(screen)
	for _, s := range []string{"Agent room", "2 panes", "Claude Code", "missing-monitor"} {
		if !strings.Contains(shown, s) {
			t.Fatalf("missing %s in %s", s, shown)
		}
	}
	if strings.Contains(shown, "private") {
		t.Fatal("private text in report")
	}
	keyboard(w, tcell.KeyEscape)
	if w.name != before || w.draft.text() != prompt || w.attachment != "private context" {
		t.Fatal("inspection modified workspace")
	}
}
