package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

// Keep private input and output on one leaf, outside the shared Mod catalog
// and the ordinary Mod pane's context attachment path.
type statusFormView struct {
	id, path, digest, provider string
	form                       *modForm
}

func (w *workspace) paintedStatusForm(n *node, e *mod.Entry) *modForm {
	if e == nil || n.state == nil {
		return nil
	}
	v := n.state.statusForm
	if v == nil || v.id != e.ID || v.path != e.Path || v.digest != e.Digest || v.provider != w.provider().ID {
		return nil
	}
	return v.form
}

func (w *workspace) drawStatusForm(p painter, r rect, n *node, e *mod.Entry, focus bool) {
	state := n.local()
	f := w.paintedStatusForm(n, e)
	if f == nil {
		old := state.statusForm
		var prev *modForm
		if old != nil && old.id == e.ID && old.path == e.Path && old.provider == w.provider().ID {
			prev = old.form
		}
		f = reconcileModInputs(*e, prev)
		f.reselect = old != nil
		state.statusForm = &statusFormView{e.ID, e.Path, e.Digest, w.provider().ID, f}
		state.scroll = 0
	}
	body := f.drawControls(p, r, e, focus)
	if f.reselect {
		p.line(body, 0, "Form changed", p.Warning, p.Canvas, false)
		return
	}
	f.refreshTemplate(e)
	if f.inputsChanged() {
		p.line(body, 0, "Check field values", p.Warning, p.Canvas, false)
	} else if f.renderID != "" {
		state.scroll = p.markdown(body, f.result, state.scroll)
	} else {
		hint := "Enter Preview"
		if body.w >= 28 {
			hint = "Enter to preview locally"
		}
		p.line(body, 0, hint, p.Muted, p.Canvas, false)
	}
}

// A removed or rebound form must stay forgotten even if the original
// manifest reappears before returning from a comparison or a layout change.
func (w *workspace) checkSavedForms(clearAll bool) {
	check := func(saved *layoutCheckpoint) {
		if saved == nil || len(saved.forms) == 0 {
			return
		}
		if clearAll {
			saved.forms = nil
			return
		}
		e := w.boundForm(&node{Pane: "status"})
		for i, v := range saved.forms {
			if e == nil || v.id != e.ID || v.path != e.Path || v.digest != e.Digest || v.provider != w.provider().ID {
				delete(saved.forms, i)
			}
		}
	}
	check(w.priorLayout)
	if prior := w.parallel.prior; prior != nil {
		check(prior.layout)
	}
}
