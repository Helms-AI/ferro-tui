package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

// Bound forms can render only into their own pane. Never forward their
// controls to a registered Mod command or to the hidden Status pane.
func (w *workspace) statusFormKey(n *node, e *mod.Entry, k *tcell.EventKey) bool {
	switch k.Key() {
	case tcell.KeyCtrlG, tcell.KeyCtrlK:
		w.notice = "Choose the original pane before sharing"
		return true
	case tcell.KeyRune, tcell.KeyEnter, tcell.KeyDown, tcell.KeyUp, tcell.KeyLeft, tcell.KeyRight,
		tcell.KeyHome, tcell.KeyEnd, tcell.KeyCtrlA, tcell.KeyCtrlE, tcell.KeyCtrlU, tcell.KeyBackspace, tcell.KeyBackspace2, tcell.KeyDelete,
		tcell.KeyPgUp, tcell.KeyPgDn:
	default:
		return false
	}
	f := w.paintedStatusForm(n, e)
	if f == nil {
		return true
	}
	w.notice = ""
	switch k.Key() {
	case tcell.KeyPgUp, tcell.KeyPgDn:
		w.page(k.Key())
	case tcell.KeyEnter:
		if f.reselect || !e.Current() {
			w.notice = "Form changed · select Preview again"
			return true
		}
		values := f.values()
		preview, err := e.Manifest.PreviewTemplate(values)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		f.setTemplate(f.primary.ID, preview.Template, values)
		n.local().scroll = 0
	default:
		f.editKey(e, k)
	}
	return true
}

func (w *workspace) statusTextField() *editor {
	n := w.active()
	e := w.boundForm(n)
	if e == nil {
		return nil
	}
	f := w.paintedStatusForm(n, e)
	if f == nil || f.chosen >= len(e.Fields) || e.Fields[f.chosen].Kind != "text" {
		return nil
	}
	return f.fields[e.Fields[f.chosen].ID]
}

func (w *workspace) clickStatusForm(t tile, e *mod.Entry, row int) {
	f := w.paintedStatusForm(t.pane, e)
	if f == nil || row < 0 {
		return
	}
	start, count := formRows(e, f, t.h-2)
	if row >= count {
		return
	}
	f.chosen = start + row
	f.chooseCommand(e)
	if f.chosen >= len(e.Fields) {
		w.statusFormKey(t.pane, e, tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	} else if e.Fields[f.chosen].Kind != "text" {
		f.editKey(e, tcell.NewEventKey(tcell.KeyRight, 0, 0))
	}
}
