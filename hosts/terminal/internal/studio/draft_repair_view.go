package studio

import (
	"regexp"

	"github.com/gdamore/tcell/v2"
)

var repairDraftRequest = regexp.MustCompile(`(?i)^(?:please +)?(?:fix|repair) +(?:the +)?broken +links?[.!]?$`)

type draftRepairView struct {
	fromReview   bool
	reviewScroll int
	data         *draftRepair
	rows         []option
	query        editor
	matches      []libraryRef
	broken       int
	selected     int
}

func (w *workspace) reviewDraftLinks() {
	data, err := w.startDraftRepair()
	if err != nil {
		w.notice = err.Error()
		return
	}
	v := &draftRepairView{data: data}
	v.showLinks()
	w.mods.builder.repairs = v
	w.notice = ""
}

func (v *draftRepairView) showLinks() {
	v.data.candidates = nil
	v.matches = nil
	v.query.set("")
	v.selected = v.broken
	v.rows = make([]option, len(v.data.links))
	for i, r := range v.data.links {
		v.rows[i] = option{label: r.broken.label() + " · " + r.broken.id, detail: r.status}
	}
}

func (v *draftRepairView) filter() {
	v.selected = 0
	v.matches = filterReplacements(v.data.candidates, v.query.text())
	v.rows = make([]option, len(v.matches))
	for i, ref := range v.matches {
		v.rows[i] = option{label: ref.name, detail: ref.id}
	}
}

func repairArea(width, height int) rect { return rect{0, 3, width, height - 6} }

func (w *workspace) drawDraftRepair(p painter, v *draftRepairView) {
	r := rect{0, 0, p.w, p.h}
	title := repairMenu
	hint := "Select a link to repair"
	if len(v.data.candidates) > 0 {
		title = replacementMenu
		p.entry(rect{0, 2, p.w, 1}, "Search", v.query, "Name or ID…", true)
		if len(v.rows) == 0 {
			p.line(r, 3, "No matches · Ctrl+U clears", p.Muted, p.Canvas, false)
		} else if row := v.rows[v.selected]; width(row.label)+width(row.detail)+6 > p.w && w.notice == "" {
			// Validated Mod IDs are ASCII and fit on two lines at minimum width.
			id := "ID " + row.detail
			split := min(len(id), max(1, p.w-4))
			p.line(r, p.h-3, id[:split], p.Muted, p.Canvas, false)
			p.line(r, p.h-2, id[split:], p.Muted, p.Canvas, false)
		}
		hint = "Replace " + v.data.links[v.broken].broken.id
	} else if row := v.rows[v.selected]; width(row.label)+width(row.detail)+6 > p.w {
		hint = row.detail
	}
	p.line(r, 0, title, p.Text, p.Canvas, true)
	p.line(r, 1, hint, p.Muted, p.Canvas, false)
	p.list(repairArea(p.w, p.h), v.rows, v.selected, true)
	if w.notice != "" {
		p.line(r, p.h-2, w.notice, p.Warning, p.Canvas, false)
	}
	if len(v.rows) == 0 {
		p.line(r, p.h-1, "Esc Back", p.Muted, p.Canvas, false)
		return
	}
	p.line(r, p.h-1, "↑↓ Move  Enter Choose  Esc Back", p.Muted, p.Canvas, false)
}

func (w *workspace) draftRepairKey(v *draftRepairView, k *tcell.EventKey) {
	key := k.Key()
	if w.pasting {
		return
	}
	w.notice = ""
	if len(v.rows) == 0 && key == tcell.KeyEnter {
		return
	}
	switch key {
	case tcell.KeyUp:
		v.selected = max(0, v.selected-1)
	case tcell.KeyDown:
		v.selected = min(max(0, len(v.rows)-1), v.selected+1)
	case tcell.KeyHome:
		v.selected = 0
	case tcell.KeyEnd:
		v.selected = max(0, len(v.rows)-1)
	case tcell.KeyEscape, tcell.KeyCtrlC:
		if len(v.data.candidates) > 0 {
			v.showLinks()
		} else {
			w.finishDraftRepair(v, false)
		}
	case tcell.KeyEnter:
		if len(v.data.candidates) == 0 {
			links := v.data.links
			refs, err := w.draftCandidates(v.data, links[v.selected])
			if err != nil {
				w.notice = err.Error()
				return
			}
			if len(refs) == 0 {
				w.notice = "No compatible replacement"
				return
			}
			v.broken, v.selected = v.selected, 0
			v.data.candidates = refs
			v.filter()
			return
		}
		if err := w.applyDraftRepair(v.data, v.data.links[v.broken], v.matches[v.selected]); err != nil {
			w.notice = err.Error()
			return
		}
		w.finishDraftRepair(v, true)
	default:
		if len(v.data.candidates) > 0 {
			before := v.query.text()
			v.query.edit(k)
			if before != v.query.text() {
				v.filter()
			}
		}
	}
}

func (w *workspace) draftRepairMouse(v *draftRepairView, width, height, x, y int, click bool, direction tcell.Key) {
	if !click {
		w.draftRepairKey(v, tcell.NewEventKey(direction, 0, 0))
		return
	}
	area := repairArea(width, height)
	if x < 0 || x >= width || y < area.y || y >= area.y+area.h {
		return
	}
	i := rangeStart(len(v.rows), v.selected, area.h) + y - area.y
	if i < len(v.rows) {
		v.selected = i
		w.draftRepairKey(v, tcell.NewEventKey(tcell.KeyEnter, 0, 0))
	}
}

func (w *workspace) finishDraftRepair(v *draftRepairView, changed bool) {
	w.mods.builder.repairs = nil
	if !v.fromReview {
		return
	}
	w.menuAt(wizardMenu)
	if changed {
		after, _ := w.mods.builder.history.Current()
		w.mods.wizard.design.proposal.View = after.View
	} else {
		w.scroll = v.reviewScroll
	}
}
