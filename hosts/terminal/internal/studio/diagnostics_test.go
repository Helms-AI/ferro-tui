package studio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

func errorsPane(t *testing.T) *pointerTest {
	t.Helper()
	p := newPointerTest(t, "Tools")
	if err := os.WriteFile(filepath.Join(p.dir, "main.ferro"), []byte("namespace app;\nfn test() {\n   missing()\n}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	p.refresh()
	p.show("output")
	p.resultName = "Check project"
	p.output = "Complete report"
	p.setDiagnostics([]runner.Diagnostic{
		{File: "./main.ferro", Line: 2, Column: 1, Message: "Bad declaration"},
		{File: filepath.Join(p.dir, "main.ferro"), Line: 3, Column: 4, Message: "Unknown function"},
	})
	p.paint(p.screen)
	return p
}

func TestDiagnosticSelectionAndAttachment(t *testing.T) {
	p := errorsPane(t)
	w := p.workspace
	if text := screenText(p.screen); !strings.Contains(text, "main.ferro:2:1") || !strings.Contains(text, "Unknown function") {
		t.Fatalf("missing errors\n%s", text)
	}
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyCtrlG)
	if w.active().Pane != "chat" || !strings.Contains(w.attachment, "main.ferro:3:4") || !strings.Contains(w.attachment, "Unknown function") || strings.Contains(w.attachment, "Bad declaration") || strings.Contains(w.attachment, p.dir) {
		t.Fatalf("wrong attachment %q", w.attachment)
	}
	w.show("output")
	keyboard(w, tcell.KeyEnter)
	if s := w.active().local(); w.active().Pane != "source" || s.path != "main.ferro" || s.line != 3 || s.column != 4 {
		t.Fatalf("location not revealed: %+v / %s", s, w.notice)
	}
}

func TestDiagnosticMouseOpensMessageRow(t *testing.T) {
	p := errorsPane(t)
	for _, pane := range p.frame.panes {
		if pane.pane.Pane == "output" {
			p.at(pane.x+2, pane.y+5, tcell.Button1)
			if p.active().Pane != "source" || p.active().local().line != 3 {
				t.Fatalf("clicked wrong location: %s", p.notice)
			}
			return
		}
	}
	t.Fatal("missing output pane")
}

func TestDiagnosticListAndFallback(t *testing.T) {
	p := errorsPane(t)
	var ds []runner.Diagnostic
	for i := 1; i <= 65; i++ {
		ds = append(ds, runner.Diagnostic{File: "main.ferro", Line: i, Column: 1, Message: fmt.Sprintf("Error %d", i)})
	}
	p.setDiagnostics(ds)
	p.screen.SetSize(40, 14)
	p.paint(p.screen)
	keyboard(p.workspace, tcell.KeyPgDn)
	if p.diagnostics.selected < 2 {
		t.Fatal("page didn't advance")
	}
	keyboard(p.workspace, tcell.KeyEnd)
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Error 65") {
		t.Fatal("last item unreachable")
	}
	typeText(p.workspace, "r")
	p.paint(p.screen)
	if !strings.Contains(screenText(p.screen), "Complete report") {
		t.Fatal("missing report")
	}
	typeText(p.workspace, "r")
	if !p.hasDiagnostics() {
		t.Fatal("could not return from transcript")
	}
	p.setDiagnostics(nil)
	p.paint(p.screen)
	if p.hasDiagnostics() || !strings.Contains(screenText(p.screen), "Complete report") {
		t.Fatal("raw output fallback failed")
	}
}

func TestDiagnosticRefusesUnsafeOrVanishedFiles(t *testing.T) {
	p := errorsPane(t)
	external := filepath.Join(t.TempDir(), "other.ferro")
	if err := os.WriteFile(external, []byte("other source"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(p.dir, "link.ferro")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(p.dir, "main.ferro")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ file, cue string }{
		{"../other.ferro", "outside"},
		{external, "outside"},
		{"link.ferro", "link"},
		{"main.ferro", "missing"},
	} {
		p.setDiagnostics([]runner.Diagnostic{{File: tc.file, Line: 1, Column: 1, Message: "Check failed"}})
		keyboard(p.workspace, tcell.KeyEnter)
		if p.active().Pane != "output" || !strings.Contains(strings.ToLower(p.notice), tc.cue) {
			t.Errorf("expected %q for %s, got %q", tc.cue, tc.file, p.notice)
		}
	}
}
