package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func statusInputFixture(t *testing.T) (*workspace, *mod.Entry, tcell.SimulationScreen) {
	t.Helper()
	w, e := withMod(t, previewExample(), nil)
	w.layout, w.focus = node{Pane: "status"}, 0
	w.prefs.Panes = map[string]paneBinding{"status": {Form: e.ID, Path: e.Path}}
	w.draft.set("unsent")
	w.attachment = "private"
	s := composerScreen(t, 40, 14)
	w.paint(s)
	return w, w.modNamed(e.ID), s
}

func TestStatusFormEditsAndPaste(t *testing.T) {
	w, e, s := statusInputFixture(t)
	typeText(w, "old")
	keyboard(w, tcell.KeyCtrlU)
	w.pasting = true
	typeText(w, "Ada")
	keyboard(w, tcell.KeyEnter)
	typeText(w, "Lovelace")
	w.pasting = false
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyRight)
	keyboard(w, tcell.KeyDown)
	typeText(w, " ")
	w.pasting = true
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	w.pasting = false
	keyboard(w, tcell.KeyEnter)
	f := w.paintedStatusForm(w.active(), e)
	if f == nil || f.result != "Hello Ada Lovelace / High / true" || f.chosen != 2 {
		t.Fatal("local edit or preview failed", w.notice)
	}
	if w.mods.forms[e.ID].fields["who"].text() != "" || w.mods.forms[e.ID].result != "" {
		t.Fatal("edited the original Mod pane")
	}
	w.paint(s)
	if text := screenText(s); !strings.Contains(text, "Enter Preview") || strings.Contains(text, "Enter Run") {
		t.Fatal("misleading footer", text)
	}
	for _, key := range []tcell.Key{tcell.KeyCtrlG, tcell.KeyCtrlK} {
		keyboard(w, key)
		if !strings.Contains(w.notice, "original pane") || w.attachment != "private" || w.menu != "" || w.draft.text() != "unsent" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 {
			t.Fatal("shared or dispatched status form", w.notice)
		}
	}
}

func TestStatusFormPointerInput(t *testing.T) {
	w, e, s := statusInputFixture(t)
	tile := w.frame.panes[0]
	click := func(row int) {
		for _, button := range []tcell.ButtonMask{tcell.Button1, tcell.ButtonNone} {
			w.mouse(s, tcell.NewEventMouse(tile.x+3, tile.y+2+row, button, tcell.ModNone))
		}
	}
	click(-1)
	click(1)
	click(2)
	click(0)
	typeText(w, "Ada")
	click(3)
	f := w.paintedStatusForm(w.active(), e)
	if f == nil || f.chosen != 3 || f.result != "Hello Ada / High / true" || w.confirm != nil || w.busy != "" || len(w.runs.latest) != 0 {
		t.Fatal("clicks failed to preview locally", w.notice)
	}
}

func TestStatusFormStaleInput(t *testing.T) {
	w, e, s := statusInputFixture(t)
	f := w.paintedStatusForm(w.active(), e)
	if f == nil {
		t.Fatal("status form not painted")
	}
	typeText(w, "Ada")
	if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
		t.Fatal(err)
	}
	before := f.result
	keyboard(w, tcell.KeyEnter)
	if f.result != before || w.notice == "" {
		t.Fatal("rendered a stale file")
	}
	e.Digest = "changed"
	typeText(w, "hidden")
	w.pasting = true
	typeText(w, "pasted")
	w.pasting = false
	tile := w.frame.panes[0]
	w.mouse(s, tcell.NewEventMouse(tile.x+3, tile.y+3, tcell.Button1, tcell.ModNone))
	if f.fields["who"].text() != "Ada" || f.chosen != 0 || w.draft.text() != "unsent" || w.confirm != nil || w.busy != "" {
		t.Fatal("unpainted update accepted input")
	}
}

func TestStatusFormRawPasteAndCursor(t *testing.T) {
	w, e, _ := statusInputFixture(t)
	w.pasting = true
	for _, r := range "a\rb\tc" {
		w.key(tcell.NewEventKey(tcell.KeyRune, r, 0))
	}
	w.pasting = false
	keyboard(w, tcell.KeyCtrlA)
	keyboard(w, tcell.KeyDelete)
	typeText(w, "A")
	keyboard(w, tcell.KeyCtrlE)
	keyboard(w, tcell.KeyBackspace2)
	typeText(w, "C")
	keyboard(w, tcell.KeyEnter)
	f := w.paintedStatusForm(w.active(), e)
	if f.result != "Hello A b C / Low / false" {
		t.Fatal("unexpected pasted value", f.result, w.notice)
	}
}
