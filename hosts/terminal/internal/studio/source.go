package studio

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// State follows the leaf through moves and stays out of saved settings.
type paneState struct {
	statusForm                                     *statusFormView
	dashboard                                      *dashboardPane
	citations                                      []citationHit
	finder                                         *transcriptFinder
	jump                                           exchangeJump
	reading                                        textAnchor
	scroll, selection                              int
	pinned, path, text, query                      string
	matches                                        []int
	match, line, column, anchor, subrow, lastWidth int
	reveal                                         bool
}

func (n *node) local() *paneState {
	if n.state == nil {
		n.state = &paneState{}
	}
	return n.state
}

func (w *workspace) sourceFor(s *paneState) (string, string) {
	if s.pinned != "" {
		return s.pinned, s.text
	}
	if len(w.files) == 0 {
		return "", ""
	}
	name := w.files[w.file]
	if s.path != name || s.text != w.source {
		*s = paneState{path: name, text: w.source}
	}
	return name, w.source
}

func (s *paneState) find(q string) {
	s.query = q
	s.matches = nil
	s.match, s.line, s.column = 0, 0, 0
	if q == "" {
		return
	}
	for i, row := range strings.Split(s.text, "\n") {
		if strings.Contains(strings.ToLower(row), strings.ToLower(q)) {
			s.matches = append(s.matches, i+1)
		}
	}
	s.next(0)
}
func (s *paneState) next(delta int) {
	if n := len(s.matches); n != 0 {
		s.match = (s.match + delta + n) % n
		s.line = s.matches[s.match]
		s.reveal = true
	}
}
func (w *workspace) sourceKey(k *tcell.EventKey) bool {
	if k.Key() != tcell.KeyRune {
		return false
	}
	n := w.active()
	s := n.local()
	name, _ := w.sourceFor(s)
	switch k.Rune() {
	case 's', 'o':
		if k.Rune() == 's' {
			w.menuAt("Open beside")
		} else {
			w.menuAt("Open file")
		}
	case 'p':
		if s.pinned != "" {
			*s = paneState{}
			w.sourceFor(s)
		} else {
			s.pinned = name
		}
	case '/':
		w.field("Find in "+name, func(q string) {
			s.find(q)
			if q != "" && len(s.matches) == 0 {
				w.notice = "No matching lines"
			}
		})
		w.query.set(s.query)
	case 'n':
		s.next(1)
	case 'N':
		s.next(-1)
	default:
		return false
	}
	return true
}
func (w *workspace) openFile(file string, beside bool) {
	w.menuAt("")
	text, err := w.readSource(file)
	if err != nil {
		w.notice = err.Error()
		return
	}
	n := w.active()
	if beside {
		old := *n
		n.divide("row", "source")
		if w.layout.validate(0) != nil {
			*n = old
			w.notice = "Layout limit reached"
			return
		}
		if old.Pane == "source" && !w.binding(n.A).active() {
			s := n.A.local()
			s.pinned, _ = w.sourceFor(s)
		}
		n = n.B
		w.focus++
		w.zoom = false
		w.remember()
	}
	n.state = &paneState{pinned: file, path: file, text: text}
}
func (w *workspace) followFile() {
	for i, n := range w.layout.leaves() {
		if n.Pane == "source" && n.local().pinned == "" {
			w.focus = i
			return
		}
	}
	for i, n := range w.layout.leaves() {
		if n.Pane == "source" {
			w.focus = i
			if n.local().pinned != w.files[w.file] {
				w.openFile(w.files[w.file], true)
			}
			return
		}
	}
	w.show("source")
}
func (w *workspace) openDiagnostic(path string, line, column int) error {
	path = filepath.Clean(path)
	text, err := w.readSource(path)
	if err != nil {
		return err
	}
	if line < 1 || line > strings.Count(text, "\n")+1 {
		return errors.New("Line outside source preview")
	}
	w.show("source")
	w.file = slices.Index(w.files, path)
	w.source = text
	w.followFile()
	s := w.active().local()
	if s.pinned != "" && s.pinned != path {
		return errors.New("No room for another source · unpin a file first")
	}
	w.active().state = &paneState{pinned: s.pinned, path: path, text: text, line: line, column: max(1, column), reveal: true}
	return nil
}
func (w *workspace) sourceTitle(s *paneState) string {
	name, _ := w.sourceFor(s)
	if name == "" {
		return "Source"
	}
	if s.pinned != "" {
		name = "Pinned · " + name
	}
	if len(s.matches) > 0 {
		return fmt.Sprintf("%s · %d / %d", name, s.match+1, len(s.matches))
	}
	if s.line > 0 && s.column > 0 {
		return fmt.Sprintf("%s:%d:%d", name, s.line, s.column)
	}
	return name
}
func sourceLines(p painter, r rect, text string, highlight int) ([]line, []int) {
	var rows []line
	var starts []int
	for i, s := range strings.Split(text, "\n") {
		starts = append(starts, len(rows))
		for j, part := range wrap(s, max(2, r.w-11)) {
			prefix := "       "
			if j == 0 {
				prefix = fmt.Sprintf("%5d  ", i+1)
			}
			fg := p.Text
			if strings.HasPrefix(strings.TrimSpace(s), "//") {
				fg = p.Quiet
			}
			if i+1 == highlight {
				fg = p.Focus
			}
			rows = append(rows, line{prefix + part, fg, i+1 == highlight})
		}
	}
	return rows, starts
}

// A pinned source and a follow-selection pane share the renderer with
// citations, but the host alone resolves the current file and its presence.
type sourceSnapshot struct {
	text           string
	empty, missing bool
}

func (w *workspace) drawSource(p painter, r rect, s *paneState) {
	path, text := w.sourceFor(s)
	view := sourceSnapshot{text: text, empty: path == "", missing: s.pinned != "" && !slices.Contains(w.files, path)}
	view.draw(p, r, s)
}

func (view sourceSnapshot) draw(p painter, r rect, s *paneState) {
	if view.empty {
		p.line(r, 0, "Open a project containing .ferro files.", p.Muted, p.Canvas, false)
		return
	}
	if view.missing {
		p.line(r, 0, "File is missing · Ctrl+L to refresh", p.Warning, p.Canvas, false)
		return
	}
	rows, starts := sourceLines(p, r, view.text, s.line)
	if s.reveal && s.line > 0 && s.line <= len(starts) {
		s.scroll = max(0, starts[s.line-1]-r.h/3)
		s.reveal = false
	} else if s.lastWidth != r.w && s.anchor < len(starts) {
		s.scroll = starts[s.anchor] + s.subrow
	}
	s.lastWidth = r.w
	s.scroll = p.lines(r, rows, s.scroll, false)
	idx, ok := slices.BinarySearch(starts, s.scroll)
	if !ok {
		idx--
	}
	s.anchor, s.subrow = idx, s.scroll-starts[idx]
}
