package studio

import (
	"fmt"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/patch"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

// Retain exactly one restore point for this workspace, outside preferences.
type sourceEdits struct {
	undoTarget *runner.Diagnostic
	pending    *hunkReview
	undo       *patch.Undo
}

type hunkReview struct {
	target  *runner.Diagnostic
	review  *patch.Review
	index   int
	result  bool
	cached  []line
	columns int
	theme   palette
}

func (w *workspace) undoSource() {
	undo := w.edits.undo
	switch {
	case w.prefs.Mode == "Read only":
		w.notice = "Edits disabled"
	case w.busy != "":
		w.notice = "Finish the active task first"
	case undo == nil:
		w.notice = "No source edit to undo"
	default:
		w.menuAt("")
		w.ask("Undo the last edit to "+undo.Path()+"?", func() {
			if w.edits.undo != undo || w.prefs.Mode == "Read only" || w.busy != "" {
				w.notice = "Cannot undo this edit now"
				return
			}
			if err := undo.Revert(); err != nil {
				w.notice = err.Error()
				return
			}
			w.edits.undo = nil
			w.sourceChanged(w.edits.undoTarget)
			w.edits.undoTarget = nil
			w.notice = "Restored " + fit(undo.Path(), 36) + " · Ctrl+T Check"
		})
	}
}

// Paging and line scrolling continue through the common Review handler.
func (w *workspace) hunkKey(k *tcell.EventKey) bool {
	h := w.edits.pending
	if h == nil {
		return false
	}
	r := h.review
	switch k.Key() {
	case tcell.KeyLeft, tcell.KeyRight:
		if h.result {
			return true
		}
		if k.Key() == tcell.KeyLeft {
			h.index = max(0, h.index-1)
		} else {
			h.index = min(r.Len()-1, h.index+1)
		}
	case tcell.KeyRune:
		switch k.Rune() {
		case ' ':
			if h.result {
				return true
			}
			r.Toggle(h.index)
		case 'p':
			h.result = !h.result
		case 'd':
			w.edits.pending = nil
			w.proposal = proposal{}
			w.menuAt("")
			return true
		default:
			return false
		}
	case tcell.KeyEnter:
		switch {
		case w.prefs.Mode == "Read only":
			w.notice = "Edits disabled"
		case w.busy != "":
			w.notice = "Finish the active task first"
		case r.Count() == 0:
			w.notice = "Select at least one hunk"
		default:
			if _, err := r.Preview(); err != nil {
				w.notice = err.Error()
				return true
			}
			question := fmt.Sprintf("Apply %d of %d hunks to %s?", r.Count(), r.Len(), r.Path())
			if r.Len() == 1 {
				question = "Apply one hunk to " + r.Path() + "?"
			}
			w.ask(question, func() {
				if w.edits.pending == h && w.proposal.kind == "diff" {
					w.accept()
				}
			})
		}
		return true
	default:
		return false
	}
	w.scroll = 0
	h.cached = nil
	return true
}

func (h *hunkReview) footer(cols int) string {
	hint := "Space Toggle   p Preview"
	if h.review.Len() > 1 {
		hint = "←→ Hunk   " + hint
	}
	if h.result {
		hint = "p Hunks   ↑↓ Scroll"
	}
	if width(hint)+16 <= cols {
		hint += "   PgUp/PgDn"
	}
	return hint
}

func (h *hunkReview) rows(p painter, cols int) []line {
	// A source preview can be up to 1 MiB. Rewrap only on navigation,
	// selection, theme or size changes, never for every scroll step.
	if h.cached != nil && h.columns == cols && h.theme == p.palette {
		return h.cached
	}
	h.columns, h.theme = cols, p.palette
	h.cached = nil
	text := h.review.Hunk(h.index).Diff
	if h.result {
		preview, err := h.review.Preview()
		if err != nil {
			return []line{{err.Error(), p.Warning, false}}
		}
		text = strings.TrimSuffix(preview, "\n")
	}
	for raw := range strings.SplitSeq(text, "\n") {
		fg := p.Text
		if !h.result {
			switch {
			case strings.HasPrefix(raw, "+"):
				fg = p.Good
			case strings.HasPrefix(raw, "-"):
				fg = p.Danger
			case strings.HasPrefix(raw, "@@"):
				fg = p.Muted
			}
		}
		for _, part := range wrap(raw, cols) {
			h.cached = append(h.cached, line{part, fg, false})
		}
	}
	return h.cached
}

func (w *workspace) drawHunks(p painter) {
	r := w.menuBox(p)
	h := w.edits.pending
	review := h.review
	p.line(r, 0, review.Path(), p.Text, p.Canvas, true)
	summary := fmt.Sprintf("Result · %d selected", review.Count())
	if !h.result {
		status := "Included"
		if !review.Hunk(h.index).Included {
			status = "Excluded"
		}
		summary = fmt.Sprintf("Hunk %d/%d · %s", h.index+1, review.Len(), status)
		count := fmt.Sprintf(" · %d selected", review.Count())
		if review.Len() > 1 && review.Count() > 0 && width(summary+count) <= r.w-4 {
			summary += count
		}
	}
	p.line(r, 1, summary, p.Muted, p.Canvas, false)
	hint := "Enter Apply  d Discard  Esc Back"
	if review.Count() == 0 {
		hint = "d Discard  Esc Back"
	}
	p.line(r, 2, hint, p.Muted, p.Canvas, false)
	r.y += 4
	r.h -= 4 + max(0, len(wrap(w.notice, p.w-4))-2)
	if r.h > 0 {
		w.scroll = p.lines(r, h.rows(p, r.w-4), w.scroll, false)
	}
}
