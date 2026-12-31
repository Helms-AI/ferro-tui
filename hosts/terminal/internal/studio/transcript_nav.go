package studio

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

// Search is local to one pane. It paints a temporary view instead of moving
// the normal text anchor, so Esc can resume reading even as the stream grows.
type transcriptFinder struct {
	query           editor
	selected, count int
}
type exchangeJump struct {
	step  int
	index int // one-based position among prompts, including the active question
	seen  int
}

func (w *workspace) hasTranscript(n *node) bool {
	switch n.Pane {
	case "chat":
		return len(w.history) > 0 || w.live.Len() > 0
	case "agent":
		s := w.parallel.session(n.Agent)
		return len(s.history) > 0 || s.cancel != nil
	}
	return false
}

func (w *workspace) navigateChat(command, arg string) bool {
	n := w.active()
	if n.Pane != "chat" && n.Pane != "agent" || command != "find" && command != "prev" && command != "next" {
		return false
	}
	if command != "find" && strings.TrimSpace(arg) != "" {
		w.notice = "/" + command + " takes no arguments"
		return false
	}
	if w.menu != "" {
		w.menuAt("")
	}
	if !w.hasTranscript(n) {
		w.notice = "No messages yet"
		return true
	}
	state := n.local()
	switch command {
	case "find":
		state.finder = &transcriptFinder{}
		state.finder.query.set(clean(arg))
	case "prev", "next":
		state.finder = nil
		if command == "prev" {
			state.jump.step--
		} else {
			state.jump.step++
		}
	}
	w.notice = ""
	return true
}

func (w *workspace) transcriptKey(k *tcell.EventKey) bool {
	n := w.active()
	if n.Pane != "chat" && n.Pane != "agent" {
		return false
	}
	state := n.local()
	finder := state.finder
	if w.pasting {
		if finder == nil {
			return false
		}
		switch k.Key() {
		case tcell.KeyRune:
			finder.query.insert(k.Rune())
		case tcell.KeyTab, tcell.KeyEnter, tcell.KeyCtrlJ:
			finder.query.insert(' ')
		}
		finder.selected = 0
		return true
	}
	if finder == nil {
		if k.Key() == tcell.KeyCtrlS {
			return w.navigateChat("find", "")
		}
		if k.Modifiers() == tcell.ModAlt {
			switch k.Key() {
			case tcell.KeyUp:
				return w.navigateChat("prev", "")
			case tcell.KeyDown:
				return w.navigateChat("next", "")
			}
		}
		return false
	}
	switch k.Key() {
	case tcell.KeyEscape, tcell.KeyCtrlC:
		state.finder = nil
	case tcell.KeyUp:
		if finder.count > 0 {
			finder.selected = (finder.selected + finder.count - 1) % finder.count
		}
	case tcell.KeyDown, tcell.KeyEnter:
		if finder.count > 0 {
			finder.selected = (finder.selected + 1) % finder.count
		}
	case tcell.KeyTab, tcell.KeyBacktab:
		return false
	default:
		if k.Key() == tcell.KeyEnd && k.Modifiers() == tcell.ModCtrl {
			w.jumpToLatest()
			return true
		}
		before := finder.query.text()
		finder.query.edit(k)
		if before != finder.query.text() {
			finder.selected = 0
		}
	}
	return true
}

func (f *transcriptFinder) draw(p painter, r rect, focused bool) {
	if r.h < 1 {
		return
	}
	label := ""
	if f.query.text() != "" {
		label = "No matches"
		if f.count > 0 {
			label = fmt.Sprintf("%d/%d", f.selected+1, f.count)
		}
	}
	r.y += r.h - 1
	r.h = 1
	p.fill(r, p.Surface)
	if label != "" && r.w >= width(label)+16 {
		r.w -= width(label) + 2
		p.text(r.x+r.w, r.y, width(label), label, p.Muted, p.Surface, false)
	}
	p.entry(r, "Find", f.query, "Search messages…", focused)
}

// Keep offsets in rendered rows only. This excludes hidden proposal payloads,
// status lines and attachment bodies that were never part of the transcript.
type rowRange struct{ start, end int }
type transcriptHit struct {
	rows        rowRange
	first, last int // rune offsets within the logical line
}

func (f *transcriptFinder) highlight(rows []formattedRow, bodies []rowRange) (int, bool) {
	f.count = 0
	needle := strings.ToLower(f.query.text())
	if needle == "" {
		return 0, false
	}
	var selected, first transcriptHit
	for _, body := range bodies {
		for start := body.start; start < body.end; {
			end := start
			var line strings.Builder
			for end < body.end && rows[end].line == rows[start].line {
				row := rows[end]
				for _, part := range row.parts[row.indent:] {
					line.WriteString(part.text)
				}
				end++
			}
			value := strings.ToLower(line.String())
			for at := 0; at < len(value); {
				index := strings.Index(value[at:], needle)
				if index < 0 {
					break
				}
				index += at
				if f.count == 0 || f.count == f.selected {
					left := utf8.RuneCountInString(value[:index])
					hit := transcriptHit{rowRange{start, end}, left, left + utf8.RuneCountInString(needle)}
					if f.count == 0 {
						first = hit
					}
					if f.count == f.selected {
						selected = hit
					}
				}
				f.count++
				at = index + len(needle)
			}
			start = end
		}
	}
	if f.count == 0 {
		return 0, false
	}
	if f.selected >= f.count {
		f.selected = 0
		selected = first
	}
	return selected.mark(rows), true
}

// Only copy affected span lists. The turn's cached rows remain unstyled for
// simultaneous views of the same conversation and after closing Find.
func (h transcriptHit) mark(rows []formattedRow) int {
	offset, firstRow := 0, -1
	for index := h.rows.start; index < h.rows.end; index++ {
		row := &rows[index]
		var marked spans
		for j, part := range row.parts {
			if j < row.indent {
				marked = append(marked, part)
				continue
			}
			count := utf8.RuneCountInString(part.text)
			if offset+count <= h.first || offset >= h.last {
				offset += count
				marked = append(marked, part)
				continue
			}
			if firstRow < 0 {
				firstRow = index
			}
			g := uniseg.NewGraphemes(part.text)
			start, stop := -1, 0
			for g.Next() {
				begin, end := g.Positions()
				next := offset + len(g.Runes())
				if next > h.first && offset < h.last {
					if start < 0 {
						start = begin
					}
					stop = end
				}
				offset = next
			}
			if start > 0 {
				marked = append(marked, span{part.text[:start], part.ink})
			}
			marked = append(marked, span{part.text[start:stop], part.ink | findHighlight})
			if stop < len(part.text) {
				marked = append(marked, span{part.text[stop:], part.ink})
			}
		}
		row.parts = marked
		if offset >= h.last {
			break
		}
	}
	return max(0, firstRow)
}

// The last prompt can share the viewport with several earlier prompts.
// Remember the selected prompt rather than deriving it from a clamped row.
func (j *exchangeJump) position(state *paneState, rows []formattedRow, prompts []int, height int) {
	if state.scroll != state.reading.offset || j.seen != len(prompts) {
		j.index = 0
	}
	if j.step != 0 {
		j.move(state, rows, prompts, height)
	}
	if j.index > 0 {
		at := prompts[j.index-1]
		// An exchange selected while the whole conversation fits may need
		// to be pinned as soon as a streaming reply grows past the bottom.
		if state.scroll == 0 {
			state.scroll = max(0, len(rows)-height-at)
		}
		row := &rows[at]
		for i := range row.parts {
			row.parts[i].ink |= findHighlight
		}
	}
}

func (j *exchangeJump) move(state *paneState, rows []formattedRow, prompts []int, height int) {
	j.seen = len(prompts)
	step := j.step
	j.step = 0
	if len(prompts) == 0 {
		return
	}
	index := j.index - 1
	if index < 0 {
		top := max(0, state.reading.start(rows, state.scroll, height))
		if state.scroll == 0 {
			index = len(prompts)
		} else if step < 0 {
			index = sort.SearchInts(prompts, top)
		} else {
			index = sort.SearchInts(prompts, top+1) - 1
		}
	}
	index = max(0, index+step)
	if index >= len(prompts) {
		state.scroll, j.index = 0, 0
		return
	}
	j.index = index + 1
	state.reading.offset = 0
	state.scroll = max(0, len(rows)-height-prompts[index])
}
