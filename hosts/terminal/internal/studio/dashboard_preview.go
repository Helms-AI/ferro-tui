package studio

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

type layoutCheckpoint struct {
	forms  map[int]*statusFormView
	root   node
	name   string
	focus  int
	zoom   bool
	edited bool
	preset []byte
}

func (w *workspace) saveLayout() *layoutCheckpoint {
	prior := &layoutCheckpoint{root: w.layout.clone(), name: w.name, focus: w.focus, zoom: w.zoom, edited: w.layoutEdited}
	prior.preset, _ = json.Marshal(w.prefs.Layouts[w.name])
	for i, n := range w.layout.leaves() {
		if n.state == nil || n.state.statusForm == nil {
			continue
		}
		e := w.boundForm(n)
		if w.paintedStatusForm(n, e) == nil {
			continue
		}
		if prior.forms == nil {
			prior.forms = make(map[int]*statusFormView)
		}
		prior.forms[i] = copyStatusAnswers(n.state.statusForm, e)
	}
	return prior
}

// Keep private answers outside the layout tree. Each side of a checkpoint
// gets fresh editors without undo history, preview output or provenance.
func copyStatusAnswers(view *statusFormView, e *mod.Entry) *statusFormView {
	next := *view
	next.form = reconcileModInputs(*e, nil)
	for id, buf := range next.form.fields {
		buf.set(view.form.fields[id].text())
	}
	next.form.chosen, next.form.reselect = view.form.chosen, view.form.reselect
	return &next
}

func (w *workspace) installDashboard(n node) {
	w.priorLayout = w.saveLayout()
	w.layout = n
	w.name = ""
	w.layoutEdited = true
	w.focus = 0
	w.zoom = false
	w.menuAt("")
	w.notice = "Layout applied · Ctrl+P to save or undo"
}

func (w *workspace) undoDashboard() {
	saved := w.priorLayout
	if saved == nil {
		return
	}
	w.priorLayout = nil
	w.restoreLayout(saved)
	w.menuAt("")
	w.notice = "Restored previous layout"
}

func (w *workspace) restoreLayout(saved *layoutCheckpoint) {
	w.layoutEdited = saved.edited
	w.layout, w.name, w.focus, w.zoom = saved.root.clone(), saved.name, saved.focus, saved.zoom
	for i, n := range w.layout.leaves() {
		view := saved.forms[i]
		if view == nil {
			continue
		}
		e := w.boundForm(n)
		if e == nil || view.id != e.ID || view.path != e.Path || view.digest != e.Digest ||
			view.provider != w.provider().ID || !e.Current() {
			continue
		}
		n.local().statusForm = copyStatusAnswers(view, e)
		n.local().scroll = 0
	}
	// The user might have saved over this preset since accepting the
	// dashboard. Keep the recovered layout unnamed in that case.
	current, _ := json.Marshal(w.prefs.Layouts[w.name])
	if !bytes.Equal(current, saved.preset) {
		w.name = ""
		w.layoutEdited = true
	}
}

func (w *workspace) layoutReview() bool {
	return w.menu == "Review" && w.proposal.kind == "ferro-ui"
}

func (w *workspace) previewKey(k *tcell.EventKey) bool {
	switch k.Key() {
	case tcell.KeyTab, tcell.KeyBacktab:
		n, err := decodeLayout(w.proposal.body)
		if err != nil {
			return true
		}
		count := len(n.leaves())
		step := 1
		if k.Key() == tcell.KeyBacktab {
			step = -1
		}
		w.choice = (w.choice + count + step) % count
		w.scroll = 0
		return true
	}
	return false
}

func (w *workspace) drawDashboardPreview(p painter) {
	n, err := decodeLayout(w.proposal.body)
	if err != nil {
		p.line(w.frame.area, 0, "Invalid layout", p.Warning, p.Canvas, false)
		return
	}
	count := len(n.leaves())
	index := min(w.choice, count-1)
	label := fmt.Sprintf("Layout preview · Inactive   %d / %d", index+1, count)
	p.text(2, 1, p.w-4, label, p.Text, p.Canvas, true)
	// Keep the live input, selection, scroll positions, pointer hit targets
	// and execution channels completely separate from the proposed view.
	preview := workspace{
		previewCounts: w.requestCounts(),
		menu:          "Review", layout: n, focus: index, dir: w.dir, prefs: w.prefs, agents: w.agents,
		files: w.files, file: w.file, source: w.source, ready: w.ready, commands: spec.Actions,
		scanned: w.scanned, branchName: w.branchName, gitOperation: w.gitOperation, runs: w.runs, resultName: w.resultName, output: w.output,
	}
	frame := layoutFrame{area: w.frame.area}
	frame.place(&n, frame.area, index, 0)
	for _, d := range frame.dividers {
		p.drawDivider(d, false)
	}
	for _, t := range frame.panes {
		if t.index == index {
			s := t.pane.local()
			switch t.pane.Pane {
			case "source":
				// This leaf is rebuilt every frame. Initialize its source first
				// so width reflow cannot reset the preview scroll position.
				preview.sourceFor(s)
				s.lastWidth = t.w
				s.scroll = w.scroll
			case "panel":
				w.scroll = min(w.scroll, len(t.pane.Items)-1)
				s.selection = w.scroll
			case "tools":
				w.scroll = min(w.scroll, len(spec.Actions)-1)
				preview.tool = w.scroll
			case "files":
				w.scroll = min(w.scroll, max(0, len(w.files)-1))
				preview.file = w.scroll
			default:
				s.scroll = w.scroll
			}
		}
		preview.drawTile(p, t)
		preview.file = w.file // Scrolling a list never loads or relabels a file.
		if t.index == index {
			switch t.pane.Pane {
			case "source", "output", "review", "status":
				w.scroll = t.pane.local().scroll
			}
		}
	}
	p.s.HideCursor()
}
