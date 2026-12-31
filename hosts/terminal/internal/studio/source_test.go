package studio

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sourcePair(t *testing.T) *pointerTest {
	t.Helper()
	p := newPointerTest(t, "Project")
	for _, file := range []string{"alpha.ferro", "beta.ferro"} {
		var data strings.Builder
		for i := 1; i <= 100; i++ {
			fmt.Fprintf(&data, "%s row %03d\n", file, i)
		}
		if err := os.WriteFile(filepath.Join(p.dir, file), []byte(data.String()), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p.refresh()
	p.focus = 1
	p.screen.SetSize(200, 38)
	p.paint(p.screen)
	return p
}
func TestSourceSideBySide(t *testing.T) {
	p := sourcePair(t)
	w := p.workspace
	typeText(w, "s")
	if w.menu != "Open beside" {
		t.Fatal("no comparison picker", w.menu)
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyEnter)
	typeText(w, "/row 072")
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	shown := screenText(p.screen)
	if !strings.Contains(shown, "alpha.ferro row 001") || !strings.Contains(shown, "beta.ferro row 072") {
		t.Fatal("independent sources or search missing")
	}
	keyboard(w, tcell.KeyBacktab)
	typeText(w, "/row 044")
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	p.screen.SetSize(50, 18)
	p.paint(p.screen)
	keyboard(w, tcell.KeyTab)
	p.paint(p.screen)
	p.screen.SetSize(200, 38)
	p.paint(p.screen)
	shown = screenText(p.screen)
	if !strings.Contains(shown, "alpha.ferro row 044") || !strings.Contains(shown, "beta.ferro row 072") {
		t.Fatal("lost positions")
	}
	keyboard(w, tcell.KeyCtrlG)
	if w.attachmentName != "beta.ferro" || !strings.Contains(w.attachment, "beta.ferro row 072") {
		t.Fatal("wrong attachment", w.attachmentName)
	}
}
func TestPinAndFindNext(t *testing.T) {
	p := sourcePair(t)
	w := p.workspace
	typeText(w, "p/row 0")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "n")
	keyboard(w, tcell.KeyBacktab)
	keyboard(w, tcell.KeyDown)
	p.paint(p.screen)
	shown := screenText(p.screen)
	if !strings.Contains(shown, "Pinned") || !strings.Contains(shown, "alpha.ferro row 002") || !strings.Contains(shown, "2 / 99") {
		t.Fatal("lost pinned source or match")
	}
	keyboard(w, tcell.KeyTab)
	typeText(w, "p")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "beta.ferro row 001") {
		t.Fatal("did not return to selected file")
	}
}
func TestCompactActionCues(t *testing.T) {
	p := newPointerTest(t, "Tools")
	p.screen.SetSize(40, 14)
	c := p.commands[0]
	p.ready[c.ID] = false
	p.paint(p.screen)
	if !strings.Contains(p.footer(40), "Unavailable") {
		t.Fatal("missing tool cue", p.footer(40))
	}
	p.ready[c.ID] = true
	p.layout = node{Pane: "panel", Title: "Actions", Items: []item{{Label: "Project checks for this workspace", Action: c.ID}}}
	p.paint(p.screen)
	if !strings.Contains(p.footer(40), c.Label) || !strings.Contains(p.footer(40), "Enter") {
		t.Fatal("missing panel action", p.footer(40))
	}
}
func TestPinsSurviveViewChangesButNotSettings(t *testing.T) {
	p := sourcePair(t)
	w := p.workspace
	typeText(w, "p/row 067")
	keyboard(w, tcell.KeyEnter)
	p.paint(p.screen)
	keyboard(w, tcell.KeyF4)
	keyboard(w, tcell.KeyF3)
	p.paint(p.screen)
	if shown := screenText(p.screen); !strings.Contains(shown, "Pinned") || !strings.Contains(shown, "alpha.ferro row 067") {
		t.Fatal("switching views lost source state")
	}
	w.remember()
	b, err := os.ReadFile(filepath.Join(w.config, "settings.json"))
	if err != nil || strings.Contains(string(b), "alpha.ferro") {
		t.Fatalf("settings includes session source or failed: %v", err)
	}
}
func TestDiagnosticKeepsPinnedSource(t *testing.T) {
	p := sourcePair(t)
	typeText(p.workspace, "p")
	if err := p.openDiagnostic("beta.ferro", 42, 3); err != nil {
		t.Fatal(err)
	}
	p.paint(p.screen)
	if shown := screenText(p.screen); !strings.Contains(shown, "Pinned · alpha.ferro") || !strings.Contains(shown, "beta.ferro:42:3") {
		t.Fatal("diagnostic replaced pinned view")
	}
}
