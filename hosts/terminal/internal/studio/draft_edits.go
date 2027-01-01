package studio

import (
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

// Draft history belongs to one composer. Programmatic replacement, including
// submission or a provider change, drops all snapshots via editor.set.
const draftSteps = 32

type draftSnapshot struct {
	runes               []rune
	pos, firstRow, goal int
}
type draftEdits struct {
	undo, redo []draftSnapshot
	typing     bool
}

func (e *editor) rememberDraft(stack *[]draftSnapshot) {
	if len(*stack) == draftSteps {
		*stack = slices.Delete(*stack, 0, 1)
	}
	*stack = append(*stack, draftSnapshot{slices.Clone(e.runes), e.pos, e.firstRow, e.goal})
}

func (e *editor) checkpoint() {
	e.rememberDraft(&e.edits.undo)
	e.edits.redo = nil
	e.edits.typing = false
}
func (e *editor) restoreDraft(redo bool) {
	undo, next := &e.edits.undo, &e.edits.redo
	if redo {
		undo, next = next, undo
	}
	if len(*undo) == 0 {
		return
	}
	e.rememberDraft(next)
	last := len(*undo) - 1
	saved := (*undo)[last]
	*undo = slices.Delete(*undo, last, last+1)
	e.runes, e.pos, e.firstRow, e.goal = saved.runes, saved.pos, saved.firstRow, saved.goal
	e.edits.typing = false
}

type wordClass uint8

const (
	spaces wordClass = iota
	letters
	symbols
)

func classOf(glyph string) wordClass {
	r, _ := utf8.DecodeRuneInString(glyph)
	switch {
	case unicode.IsSpace(r):
		return spaces
	case unicode.IsLetter(r) || unicode.IsNumber(r) || r == '_':
		return letters
	default:
		return symbols
	}
}

// Walk graphemes, not bytes or code points. Skip whitespace first, then a
// contiguous run of letters or symbols, including their combining marks.
func (e editor) wordBoundary(direction int) int {
	text := e.runes[:e.pos]
	pos := 0
	if direction > 0 {
		text = e.runes[e.pos:]
		pos = e.pos
	}
	it := uniseg.NewGraphemes(string(text))
	kind := spaces
	start := 0
	for it.Next() {
		next := classOf(it.Str())
		if next != kind {
			if direction > 0 && kind != spaces {
				return pos
			}
			if next != spaces {
				start = pos
			}
			kind = next
		}
		pos += utf8.RuneCountInString(it.Str())
	}
	if direction > 0 {
		return pos
	}
	return start
}

func wordDirection(k *tcell.EventKey) int {
	if k.Modifiers()&tcell.ModAlt == 0 {
		return 0
	}
	switch k.Key() {
	case tcell.KeyLeft, tcell.KeyBackspace, tcell.KeyBackspace2:
		return -1
	case tcell.KeyRight, tcell.KeyDelete:
		return 1
	case tcell.KeyRune:
		switch k.Rune() {
		case 'h':
			// Legacy terminals can encode Alt+Backspace as Escape + Ctrl+H.
			if k.Modifiers()&tcell.ModCtrl != 0 {
				return -1
			}
		case 'b':
			return -1
		case 'f', 'd':
			return 1
		}
	}
	return 0
}
func wordMotion(k *tcell.EventKey) bool {
	return k.Key() == tcell.KeyLeft || k.Key() == tcell.KeyRight || k.Key() == tcell.KeyRune && (k.Rune() == 'b' || k.Rune() == 'f')
}
func recallMotion(k *tcell.EventKey) bool {
	switch k.Key() {
	case tcell.KeyUp, tcell.KeyDown, tcell.KeyLeft, tcell.KeyRight, tcell.KeyHome, tcell.KeyEnd, tcell.KeyCtrlA, tcell.KeyCtrlE:
		return true
	}
	return wordDirection(k) != 0 && wordMotion(k)
}

func (w *workspace) activeComposer() *editor {
	if w.menu == "Ask agents" && w.choice == 0 {
		return &w.query
	}
	if w.menu != "" {
		return nil
	}
	n := w.active()
	if w.binding(n).active() {
		return nil
	}
	switch n.Pane {
	case "chat":
		return &w.draft
	case "agent":
		return &w.parallel.session(n.Agent).draft
	}
	return nil
}

func (e *editor) draftKey(k *tcell.EventKey) bool {
	key, mod := k.Key(), k.Modifiers()
	direction := wordDirection(k)
	typed := key == tcell.KeyRune && mod&(tcell.ModCtrl|tcell.ModAlt) == 0
	if !typed {
		e.edits.typing = false
	}
	switch {
	case key == tcell.KeyCtrlZ:
		e.restoreDraft(false)
	case key == tcell.KeyRune && mod == tcell.ModAlt && k.Rune() == 'y':
		e.restoreDraft(true)
	case key == tcell.KeyCtrlU:
		if len(e.runes) > 0 {
			e.checkpoint()
			e.runes = nil
			e.pos, e.firstRow, e.goal = 0, 0, 0
		}
	case direction != 0:
		target := e.wordBoundary(direction)
		if !wordMotion(k) && target != e.pos {
			e.checkpoint()
			e.runes = slices.Delete(e.runes, min(target, e.pos), max(target, e.pos))
			target = min(target, e.pos)
		}
		e.pos, e.goal = target, 0
		e.alignCaret()
	default:
		newline := key == tcell.KeyCtrlN || key == tcell.KeyEnter && mod&tcell.ModAlt != 0 || key == tcell.KeyRune && k.Rune() == 'm' && mod == tcell.ModAlt|tcell.ModCtrl
		remove := (key == tcell.KeyBackspace || key == tcell.KeyBackspace2) && e.pos > 0 || key == tcell.KeyDelete && e.pos < len(e.runes)
		if remove || len(e.runes) < inputLimit && (newline || typed && !e.edits.typing) {
			e.checkpoint()
			e.edits.typing = typed
		}
		return false
	}
	return true
}
