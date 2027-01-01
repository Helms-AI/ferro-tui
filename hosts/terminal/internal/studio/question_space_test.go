package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"strings"
	"testing"
)

func TestQuestionAnchorsUnderRecipients(t *testing.T) {
	w := fixture(t)
	w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}}
	w.askAgents()
	s := composerScreen(t, 126, 40)
	w.query.set(strings.Repeat("a", 76) + " END")
	w.paint(s)
	lines := strings.Split(screenText(s), "\n")
	_, row, visible := s.GetCursor()
	if !visible || row < 1 || !strings.Contains(lines[row-1], "[x] Codex") || !strings.Contains(lines[row], "Message "+w.query.text()) {
		t.Fatal("short question should fit on one line immediately under recipients", row)
	}
}
