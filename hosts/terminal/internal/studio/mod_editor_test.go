package studio

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func editKey(w *workspace, key tcell.Key) {
	w.modEditorKey(tcell.NewEventKey(key, 0, tcell.ModNone))
}

func TestModEditorCaret(t *testing.T) {
	p, e := fixtureMod(t)
	w := p.workspace
	e.Source = "first\r\n\t界é\r\n" + strings.Repeat("next\n", 12) + "last"
	w.editMod(e)
	if w.mods.edit == nil || w.menu != modEditor {
		t.Fatal("no editor")
	}
	p.screen.SetSize(40, 14)
	draw := func() string {
		ink := painter{p.screen, w.prefs.palette(), 40, 14}
		r := w.menuBox(ink)
		ink.fill(r, ink.Canvas)
		w.drawModEditor(ink, r)
		p.screen.Show()
		x, y, ok := p.screen.GetCursor()
		if !ok || x < r.x || x >= r.x+r.w || y < r.y || y >= r.y+r.h {
			t.Fatalf("caret outside editor %d %d", x, y)
		}
		return screenText(p.screen)
	}
	if shown := draw(); !strings.Contains(shown, "mod.json") || !strings.Contains(shown, "first") || strings.Contains(shown, "last") {
		t.Fatal(shown)
	}
	editKey(w, tcell.KeyDown)
	editKey(w, tcell.KeyEnd)
	editKey(w, tcell.KeyBackspace2)
	if got := w.mods.edit.buffer.text(); !strings.HasPrefix(got, "first\r\n\t界\r\n") {
		t.Fatal("split a glyph or newline", got)
	}
	editKey(w, tcell.KeyPgDn)
	if shown := draw(); strings.Contains(shown, "first") || strings.Contains(shown, "last") {
		t.Fatal("page did not scroll", shown)
	}
	editKey(w, tcell.KeyCtrlE)
	if shown := draw(); !strings.Contains(shown, "last") || !strings.Contains(shown, "Unsaved") {
		t.Fatal(shown)
	}
	editKey(w, tcell.KeyCtrlA)
	if shown := draw(); !strings.Contains(shown, "first") {
		t.Fatal(shown)
	}
	editKey(w, tcell.KeyCtrlU)
	editKey(w, tcell.KeyEnter)
	if w.mods.edit.buffer.text() != "\n" {
		t.Fatal("Enter did not insert newline")
	}
	editKey(w, tcell.KeyEscape)
	if w.confirm == nil {
		t.Fatal("dirty buffer discarded")
	}
	typeText(w, "n")
	if w.mods.edit == nil || w.mods.edit.buffer.text() != "\n" {
		t.Fatal("draft lost on cancel")
	}
	editKey(w, tcell.KeyEscape)
	typeText(w, "y")
	if w.menu == modEditor || w.mods.edit != nil {
		t.Fatal("discard did not close")
	}
	for _, cols := range []int{40, 60, 120} {
		if text := modEditorFooter(cols); width(text) > cols-2 || !strings.Contains(text, "Save") || !strings.Contains(text, "Esc") {
			t.Fatal(text)
		}
	}
}

func TestModEditorSaveAndReload(t *testing.T) {
	for _, change := range []string{"normal", "external", "invalid"} {
		t.Run(change, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			p := newPointerTest(t, "Chat")
			w := p.workspace
			defer w.mods.stop()
			c := w.modCatalog()
			m := modWizard{name: "Greeting", menu: "Tools"}.manifest()
			if err := c.Create(t.TempDir(), m); err != nil {
				t.Fatal(err)
			}
			entries, err := c.Scan(t.Context(), nil, func(mod.Progress) {})
			if err != nil || len(entries) != 1 || entries[0].Problem != "" {
				t.Fatal(err, entries)
			}
			e := entries[0]
			w.receiveMods(modEvent{done: true, entries: entries})
			w.editMod(e)
			if w.mods.edit == nil {
				t.Fatal("no editor")
			}
			src := strings.Replace(e.Source, "Greeting", "Welcome", 1)
			onDisk := e.Source
			switch change {
			case "external":
				onDisk = strings.Replace(e.Source, "Greeting", "External", 1)
				if err = os.WriteFile(e.Path, []byte(onDisk), 0600); err != nil {
					t.Fatal(err)
				}
			case "invalid":
				src = "{\n?"
			}
			w.mods.edit.buffer.set(src)
			editKey(w, tcell.KeyCtrlS)
			if change != "normal" {
				if w.menu != modEditor || w.notice == "" || w.mods.edit.buffer.text() != src || string(mustRead(t, e.Path)) != onDisk {
					t.Fatal("lost edits", w.notice)
				}
				return
			}
			if w.menu != modSetup || w.mods.edit != nil || w.mods.events == nil {
				t.Fatal("save did not start reload", w.menu, w.notice)
			}
			deadline := time.After(5 * time.Second)
			for w.mods.events != nil {
				select {
				case event := <-w.mods.events:
					w.receiveMods(event)
				case <-deadline:
					t.Fatal("Mod scan did not finish")
				}
			}
			if got := w.modNamed(e.ID); got == nil || got.Source != src || got.Digest == e.Digest || w.active().Pane != "mod" {
				t.Fatal("saved Mod did not reopen", w.notice)
			}
		})
	}
}

func TestModEditorReservesValidation(t *testing.T) {
	p, e := fixtureMod(t)
	p.screen.SetSize(40, 14)
	w := p.workspace
	w.editMod(e)
	keyboard(w, tcell.KeyCtrlE)
	w.notice = "line 8 · Check that the closing quote matches the opening one in your manifest"
	w.paint(p.screen)
	_, y, visible := p.screen.GetCursor()
	if !strings.Contains(strings.Join(strings.Fields(screenText(p.screen)), " "), w.notice) || !visible || y >= 13-len(wrap(w.notice, 36)) {
		t.Fatal("save error and caret must both stay visible", y, screenText(p.screen))
	}
}

func TestModEditorClick(t *testing.T) {
	p, e := fixtureMod(t)
	p.screen.SetSize(40, 14)
	w := p.workspace
	e.Source = "word\n界énd\n" + strings.Repeat("later\n", 9) + "tail"
	w.editMod(e)
	w.paint(p.screen)
	r := w.menuBox(painter{p.screen, w.prefs.palette(), 40, 14})
	x, y, _ := p.screen.GetCursor()
	p.at(x+1, y+1, tcell.Button1)
	p.at(x+1, y+1, tcell.ButtonNone)
	if got := w.mods.edit.buffer.pos; got != 5 {
		t.Fatal("click split a wide glyph", got)
	}
	p.at(x+3, y+1, tcell.Button1)
	p.at(x+3, y+1, tcell.ButtonNone)
	if got := w.mods.edit.buffer.pos; got != 8 {
		t.Fatal("click split combining marks", got)
	}
	keyboard(w, tcell.KeyCtrlE)
	w.paint(p.screen)
	_, last, _ := p.screen.GetCursor()
	p.at(x+1, last, tcell.Button1)
	p.at(x+1, last, tcell.ButtonNone)
	if got := string(w.mods.edit.buffer.runes[w.mods.edit.buffer.pos:]); got != "ail" {
		t.Fatal("scrolled click lost position", got)
	}
	p.at(x+1, r.y, tcell.Button1)
	p.at(x+1, r.y, tcell.ButtonNone)
	if got := string(w.mods.edit.buffer.runes[w.mods.edit.buffer.pos:]); got != "ail" {
		t.Fatal("header click moved caret", got)
	}
}
