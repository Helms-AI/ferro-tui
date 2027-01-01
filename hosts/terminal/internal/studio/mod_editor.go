package studio

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const modEditor = "Edit Mod"

type savedMod struct{ path, digest string }

func (s *savedMod) matches(e *mod.Entry) bool {
	return s != nil && s.path == e.Path && s.digest == e.Digest
}

// Only an exact editor save may move a live form between IDs. A different
// registration or an external replacement must never inherit typed values.
func (w *workspace) followModRename(previous string, e mod.Entry) {
	f := w.mods.forms[previous]
	if previous == e.ID || f == nil || f.path != e.Path || !w.mods.openTarget.matches(&e) {
		return
	}
	w.mods.forms[e.ID] = f
	delete(w.mods.forms, previous)
	for _, pane := range w.layout.leaves() {
		if pane.Mod == previous {
			pane.Mod = e.ID
		}
	}
}

func (w *workspace) reloadSavedMod(id, path, source string) {
	w.beginModScan(id, true)
	w.mods.openTarget = &savedMod{path, fmt.Sprintf("%x", sha256.Sum256([]byte(source)))}
}

func (w *workspace) editMod(e mod.Entry) {
	w.openManifest(e, e.JSONLocation())
}

func (w *workspace) openManifest(e mod.Entry, issue *mod.JSONLocationError) bool {
	if e.Digest == "" || !utf8.ValidString(e.Source) {
		w.notice = "Open a readable UTF-8 Mod manifest to edit it"
		return false
	}
	w.mods.edit = &modDocument{entry: e, issue: issue}
	w.mods.edit.buffer.set(e.Source)
	w.mods.edit.buffer.pos = 0
	w.mods.edit.jumpToIssue()
	w.menuAt(modEditor)
	return true
}

func (d *modDocument) jumpToIssue() {
	if d.issue == nil {
		return
	}
	e := &d.buffer
	source := e.text()
	if d.issue.Exact() && d.issue.Offset >= 0 && d.issue.Offset <= len(source) {
		e.pos = utf8.RuneCountInString(source[:d.issue.Offset])
		e.goal = 0
		e.alignCaret()
		d.beforeNewline()
	}
}

func (w *workspace) saveMod(d *modDocument) {
	d.issue = nil
	source := d.buffer.text()
	if err := w.modCatalog().Save(d.entry.Path, d.entry.Digest, source); err != nil {
		// Only the submitted manifest returns a direct decoder error.
		// Wrapped locations belong to another file, such as mods.json.
		if issue, ok := err.(*mod.JSONLocationError); ok {
			d.issue = issue
			w.notice = "Mod not saved · Check the editor"
			return
		}
		var external *mod.JSONLocationError
		if errors.As(err, &external) {
			w.notice = "Mod not saved · Check mods.json"
			return
		}
		w.notice = err.Error()
		return
	}
	// A repair or rename can change the Mod ID. Reopen the validated ID.
	var manifest mod.Manifest
	if err := json.Unmarshal([]byte(source), &manifest); err != nil {
		w.notice = err.Error()
		return
	}
	w.mods.edit = nil
	w.reloadSavedMod(manifest.ID, d.entry.Path, source)
}

// Use a display copy for tab widths and CRLF. Rune offsets still index the
// original buffer, so untouched whitespace survives a round trip.
func (d *modDocument) view() editor {
	view := d.buffer
	view.literal = true
	view.runes = []rune(strings.Map(func(r rune) rune {
		if r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)) {
			return ' '
		}
		return r
	}, d.buffer.text()))
	return view
}

func (d *modDocument) move(key tcell.Key) {
	view := d.view()
	layout := view.layout(view.columns)
	delta := 1
	if key == tcell.KeyPgDn || key == tcell.KeyPgUp {
		delta = max(1, d.height-1)
	}
	if key == tcell.KeyUp || key == tcell.KeyPgUp {
		delta = -delta
	}
	delta = max(-layout.caret, min(len(layout.rows)-1-layout.caret, delta))
	if delta != 0 {
		view.vertical(delta)
		d.buffer.pos, d.buffer.goal = view.pos, view.goal
		d.beforeNewline()
	}
}

func (d *modDocument) beforeNewline() {
	e := &d.buffer
	if e.pos > 0 && e.pos < len(e.runes) && e.runes[e.pos-1] == '\r' && e.runes[e.pos] == '\n' {
		e.pos--
	}
}

func (w *workspace) modEditorKey(k *tcell.EventKey) {
	d := w.mods.edit
	if d == nil {
		return
	}
	e := &d.buffer
	if d.issue != nil {
		before := e.text()
		defer func() {
			if before != e.text() {
				d.issue = nil
			}
		}()
	}
	switch k.Key() {
	case tcell.KeyCtrlG:
		d.jumpToIssue()
	case tcell.KeyEscape, tcell.KeyCtrlC:
		closeEditor := func() { w.mods.edit = nil; w.menuAt("") }
		if e.text() != d.entry.Source {
			w.ask("Discard unsaved edits to "+d.entry.Path+"?", closeEditor)
		} else {
			closeEditor()
		}
	case tcell.KeyCtrlS:
		w.saveMod(d)
	case tcell.KeyUp, tcell.KeyDown, tcell.KeyPgDn, tcell.KeyPgUp:
		d.move(k.Key())
	case tcell.KeyHome, tcell.KeyEnd:
		if k.Modifiers()&tcell.ModCtrl != 0 {
			e.edit(k)
			return
		}
		e.goal = 0
		if k.Key() == tcell.KeyHome {
			for e.pos > 0 && e.runes[e.pos-1] != '\n' {
				e.pos--
			}
		} else {
			for e.pos < len(e.runes) && e.runes[e.pos] != '\n' {
				e.pos++
			}
			d.beforeNewline()
		}
	case tcell.KeyEnter, tcell.KeyCtrlJ, tcell.KeyTab, tcell.KeyRune:
		r := k.Rune()
		switch k.Key() {
		case tcell.KeyEnter, tcell.KeyCtrlJ:
			r = '\n'
		case tcell.KeyTab:
			r = '\t'
		}
		if !e.insert(r) {
			w.notice = "Manifest limit · 16 KiB"
		}
		e.alignCaret()
	default:
		e.edit(k)
	}
}

func (w *workspace) drawModEditor(p painter, r rect) {
	d := w.mods.edit
	// Reserve the message area below the editor for save feedback.
	if area := w.frame.area; area.h > 0 {
		r.h = min(r.h, area.y+area.h-r.y)
	}
	if d == nil || r.w < 15 || r.h < 4 {
		return
	}
	d.buffer.alignCaret()
	e := d.view()
	heading := modEditor
	if d.recovery {
		heading = "Recovery draft"
	}
	if d.buffer.text() != d.entry.Source {
		heading += " · Unsaved"
	}
	p.line(r, 0, heading, p.Text, p.Canvas, true)
	p.line(r, 1, d.entry.Path, p.Muted, p.Canvas, false)
	if issue := d.issue; issue != nil {
		hint := issue.Hint()
		if issue.Exact() {
			hint = fmt.Sprintf("Line %d · %s · Ctrl+G", issue.Line, hint)
			if width(hint) > r.w-4 {
				hint = fmt.Sprintf("Line %d · Ctrl+G", issue.Line)
			}
		}
		p.line(r, 2, hint, p.Warning, p.Canvas, false)
	}
	r.y += 3
	r.h -= 3
	d.height = r.h
	gutter := modGutter(e)
	cols := r.w - gutter - 6
	layout := e.layout(cols)
	height := min(r.h, len(layout.rows))
	first := max(layout.caret-height+1, min(e.firstRow, layout.caret, len(layout.rows)-height))
	d.buffer.columns, d.buffer.firstRow = cols, first
	number := 1 + strings.Count(string(e.runes[:layout.rows[first].start]), "\n")
	x := r.x + 3 + gutter
	for i, row := range layout.rows[first : first+height] {
		bg := p.Canvas
		if first+i == layout.caret {
			bg = p.Surface
			p.fill(rect{r.x, r.y + i, r.w, 1}, bg)
		}
		if row.start == 0 || e.runes[row.start-1] == '\n' {
			p.text(r.x+1, r.y+i, gutter, fmt.Sprintf("%*d", gutter, number), p.Muted, bg, false)
		}
		if row.end < len(e.runes) && e.runes[row.end] == '\n' {
			number++
		}
		p.text(x, r.y+i, cols, string(e.runes[row.start:row.end]), p.Text, bg, false)
	}
	if len(layout.rows) > height {
		y := first * (height - 1) / (len(layout.rows) - height)
		p.text(r.x+r.w-1, r.y+y, 1, "┃", p.Muted, p.Canvas, false)
	}
	offset := width(string(e.runes[layout.rows[layout.caret].start:e.pos]))
	p.s.ShowCursor(x+offset, r.y+layout.caret-first)
}

func modEditorFooter(cols int) string {
	if cols >= 80 {
		return "Ctrl+S Save and reload   Ctrl+U Clear   PgUp/PgDn Move   Esc Close"
	}
	return "Ctrl+S Save   Ctrl+U Clear   Esc Back"
}
func modGutter(e editor) int {
	return len(strconv.Itoa(1 + strings.Count(e.text(), "\n")))
}

func (w *workspace) clickModEditor(r rect, x, y int) {
	d := w.mods.edit
	bodyY := r.y + 3
	if d == nil || x < r.x || x >= r.x+r.w || y < bodyY || y >= bodyY+d.height {
		return
	}
	view := d.view()
	at := view.firstRow + y - bodyY
	layout := view.layout(view.columns)
	if at >= len(layout.rows) {
		return
	}
	// Reuse vertical navigation's conversion from cells to graphemes.
	view.pos = layout.rows[at].start
	view.goal = 1 + max(0, x-r.x-3-modGutter(view))
	view.vertical(0)
	d.buffer.pos, d.buffer.goal = view.pos, 0
	d.beforeNewline()
}
