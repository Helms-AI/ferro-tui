package studio

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/gdamore/tcell/v2"
)

// The selected location belongs to the current compiler report. Arrow and
// pointer input address the same two-row entries, including after a resize.
type diagnosticList struct {
	items                  []runner.Diagnostic
	selected, page, offset int
	raw                    bool
}

func (w *workspace) setDiagnostics(items []runner.Diagnostic) {
	w.diagnostics = diagnosticList{items: slices.Clone(items)}
	for i, d := range w.diagnostics.items {
		if name, err := w.relativeSource(d.File); err == nil {
			w.diagnostics.items[i].File = name
		}
	}
}

func (w *workspace) hasDiagnostics() bool {
	return len(w.diagnostics.items) > 0 && !w.diagnostics.raw
}

func (w *workspace) relativeSource(name string) (string, error) {
	if filepath.IsAbs(name) {
		rel, err := filepath.Rel(w.dir, name)
		if err != nil {
			return "", errors.New("Location outside this project")
		}
		name = rel
	}
	if !filepath.IsLocal(name) || slices.Contains(strings.Split(filepath.ToSlash(name), "/"), "..") {
		return "", errors.New("Location outside this project")
	}
	return filepath.Clean(name), nil
}

// A diagnostic may outlive the project scan. Check the current entry and its
// parents before handing the path to the source pane's rooted file reader.
func (w *workspace) visitDiagnostic() {
	d := w.diagnostics.items[w.diagnostics.selected]
	name, err := w.diagnosticSource(d.File)
	if err != nil {
		w.notice = err.Error()
		return
	}
	if err = w.openDiagnostic(name, d.Line, d.Column); err != nil {
		w.notice = err.Error()
	}
}

func (w *workspace) diagnosticSource(file string) (string, error) {
	name, err := w.relativeSource(file)
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(w.dir)
	if err != nil {
		return "", errors.New("Cannot access this project")
	}
	defer root.Close()
	var path string
	for _, part := range strings.Split(name, string(filepath.Separator)) {
		path = filepath.Join(path, part)
		info, err := root.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return "", errors.New("Source file missing · " + name)
		}
		if err != nil {
			return "", errors.New("Cannot access source · " + name)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("Cannot follow a link in a diagnostic · " + name)
		}
		if path == name && !info.Mode().IsRegular() {
			return "", errors.New("Expected a source file · " + name)
		}
	}
	return name, nil
}

func location(d runner.Diagnostic) string {
	return fmt.Sprintf("%s:%d:%d", d.File, d.Line, d.Column)
}

func (w *workspace) diagnosticKey(k *tcell.EventKey) bool {
	list := &w.diagnostics
	if len(list.items) == 0 || w.active().Pane != "output" || w.menu != "" || w.confirm != nil {
		return false
	}
	if k.Key() == tcell.KeyRune && k.Rune() == 'r' {
		list.raw = !list.raw
		return true
	}
	position, limit := &list.selected, len(list.items)-1
	if list.raw {
		// The renderer clamps this upper bound to the actual wrapped line count.
		position, limit = &list.offset, len(w.output)
	}
	step := max(1, list.page)
	switch k.Key() {
	case tcell.KeyDown:
		*position = min(limit, *position+1)
	case tcell.KeyUp:
		*position = max(0, *position-1)
	case tcell.KeyPgDn:
		*position = min(limit, *position+step)
	case tcell.KeyPgUp:
		*position = max(0, *position-step)
	case tcell.KeyHome:
		*position = 0
	case tcell.KeyEnd:
		*position = limit
	case tcell.KeyEnter:
		if list.raw {
			return false
		}
		w.visitDiagnostic()
		return true
	case tcell.KeyCtrlG:
		if list.raw {
			return false
		}
		item := list.items[list.selected]
		if _, err := w.relativeSource(item.File); err != nil {
			w.notice = err.Error()
			return true
		}
		local, ok := w.localContextFor("output")
		if !ok {
			return true
		}
		name := location(item)
		w.attachLocal(name, name+"  "+item.Message, local)
		w.chat.attached = &item
		return true
	default:
		return false
	}
	return true
}

func diagnosticRoom(height int) int { return max(1, (height-1)/2) }

func (w *workspace) clickDiagnostic(t tile, row int) {
	if !w.hasDiagnostics() || row < 0 {
		return
	}
	list := &w.diagnostics
	room := diagnosticRoom(t.h - 2)
	i := rangeStart(len(list.items), list.selected, room) + row/2
	if row/2 < room && i < len(list.items) {
		list.selected = i
		w.visitDiagnostic()
	}
}

func (w *workspace) drawDiagnostics(p painter, r rect, focus bool) bool {
	list := &w.diagnostics
	if len(list.items) == 0 {
		return false
	}
	if list.raw {
		p.line(r, r.h-1, "r Diagnostics", p.Muted, p.Canvas, false)
		r.h--
		offset := p.lines(r, w.content(p, r, "output"), list.offset, false)
		if focus {
			list.offset = offset
			list.page = r.h
		}
		return true
	}
	room := diagnosticRoom(r.h)
	if focus {
		list.page = room
	}
	start := rangeStart(len(list.items), list.selected, room)
	for row := 0; row < room && start+row < len(list.items); row++ {
		index := start + row
		item := list.items[index]
		block := rect{r.x, r.y + 2*row, r.w, 2}
		bg, fg := p.Canvas, p.Muted
		if index == list.selected {
			bg, fg = p.Surface, p.Text
			p.fill(block, bg)
			if focus {
				p.text(block.x, block.y, 1, "▌", p.Focus, bg, true)
			}
		}
		p.line(block, 0, location(item), fg, bg, index == list.selected)
		p.line(block, 1, item.Message, p.Text, bg, false)
	}
	cue := "r Full output"
	if len(list.items) > 1 {
		cue = fmt.Sprintf("%d / %d   %s", list.selected+1, len(list.items), cue)
	}
	p.line(r, r.h-1, cue, p.Muted, p.Canvas, false)
	return true
}
