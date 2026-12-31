package studio

import (
	"github.com/gdamore/tcell/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func keyboard(w *workspace, k tcell.Key) { w.key(tcell.NewEventKey(k, 0, tcell.ModNone)) }
func typeText(w *workspace, s string) {
	for _, r := range s {
		w.key(tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone))
	}
}
func screenText(s tcell.SimulationScreen) string {
	cells, w, _ := s.GetContents()
	var b strings.Builder
	for i, c := range cells {
		if i > 0 && i%w == 0 {
			b.WriteByte('\n')
		}
		if len(c.Runes) > 0 {
			b.WriteRune(c.Runes[0])
		} else {
			b.WriteByte(' ')
		}
	}
	return b.String()
}
func TestScreens(t *testing.T) {
	w := fixture(t)
	if e := os.WriteFile(filepath.Join(w.dir, "main.ferro"), []byte("namespace main;"), 0600); e != nil {
		t.Fatal(e)
	}
	w.refresh()
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	for _, width := range []int{45, 83, 137} {
		s.SetSize(width, 29)
		for _, tc := range []struct {
			k     tcell.Key
			label string
		}{{tcell.KeyF2, "Message"}, {tcell.KeyF3, "main.ferro"}, {tcell.KeyF4, "Check project"}, {tcell.KeyF5, "Startup"}, {tcell.KeyF1, "Shortcuts"}, {tcell.KeyCtrlP, "Search"}} {
			keyboard(w, tc.k)
			w.paint(s)
			if out := screenText(s); !strings.Contains(out, tc.label) {
				t.Fatal(tc.label, out)
			}
			keyboard(w, tcell.KeyEscape)
		}
	}
	s.SetSize(12, 5)
	w.paint(s)
	if !strings.Contains(screenText(s), "Resize") {
		t.Fatal("tiny terminal")
	}
}
func TestNavigation(t *testing.T) {
	w := fixture(t)
	keyboard(w, tcell.KeyCtrlB)
	if len(w.layout.leaves()) != 3 {
		t.Fatal("did not split")
	}
	keyboard(w, tcell.KeyCtrlW)
	if len(w.layout.leaves()) != 2 {
		t.Fatal("did not close")
	}
	keyboard(w, tcell.KeyF2)
	typeText(w, "/save morning")
	keyboard(w, tcell.KeyEnter)
	if _, ok := w.prefs.Layouts["morning"]; !ok {
		t.Fatal("save")
	}
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "contrast")
	if len(w.options()) != 1 {
		t.Fatal("search", w.options())
	}
}
func TestPasteNeverConfirms(t *testing.T) {
	w := fixture(t)
	called := false
	w.ask("execute?", func() { called = true })
	w.pasting = true
	typeText(w, "y")
	keyboard(w, tcell.KeyEnter)
	if called {
		t.Fatal("pasted approval")
	}
}
func TestInitialSelection(t *testing.T) {
	w := fixture(t)
	w.menu = "Welcome"
	w.agents = nil
	keyboard(w, tcell.KeyEnter)
	p, e := loadSettings(w.config)
	if e != nil || p.Agent != "offline" {
		t.Fatal(p, e)
	}
}

func TestPanelBoundariesAndPolicy(t *testing.T) {
	w := fixture(t)
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(122, 33)
	w.paint(s)
	view := screenText(s)
	if !strings.Contains(view, "│") {
		t.Error("pane boundary invisible without color")
	}
	if strings.Count(view, "Review") > 1 {
		t.Error("duplicated policy")
	}
	keyboard(w, tcell.KeyF4)
	w.paint(s)
	if !strings.Contains(screenText(s), "─") {
		t.Error("column separation")
	}
}

func TestChatSummarizesGeneratedLayout(t *testing.T) {
	w := fixture(t)
	s := tcell.NewSimulationScreen("UTF-8")
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	defer s.Fini()
	s.SetSize(100, 24)
	text := "Try this.\n```ferro-ui\n{\"pane\":\"panel\",\"title\":\"Project\",\"items\":[{\"label\":\"Build\",\"action\":\"build\"}]}\n```"
	w.history = append(w.history, turn{"Codex", text})
	w.answer(text)
	w.paint(s)
	shown := screenText(s)
	if strings.Contains(shown, "{\"pane\"") || !strings.Contains(shown, "Workspace layout") || !strings.Contains(shown, "Try this.") {
		t.Fatal("raw generated document or missing summary")
	}
	if !strings.Contains(w.history[0].body, "ferro-ui") {
		t.Fatal("agent context lost")
	}
	if strings.Count(shown, "F6 Review") != 1 {
		t.Fatal("duplicate approval cues")
	}
}
