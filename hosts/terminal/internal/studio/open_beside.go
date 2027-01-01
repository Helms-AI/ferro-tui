package studio

import (
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var openBesideStart = regexp.MustCompile(`(?i)^(?:please +)?open +(?:my +)?(?:saved +)?(dashboard|workflow) +`)
var openBesideEnd = regexp.MustCompile(`(?i) +(?:(?:to +the +)?(left|right) +of|(above|below|beside)) +(?:the +)?chat(?: +pane)?\b`)

func openBesideRequest(text string) bool {
	return openBesideStart.MatchString(text) && openBesideEnd.MatchString(text)
}

func (w *workspace) previewOpenBeside(text string) bool {
	if !openBesideRequest(text) {
		return false
	}
	const example = "Open dashboard Desk beside Chat"
	text = strings.TrimSuffix(text, ".")
	suffix := openBesideEnd.FindStringSubmatch(text)
	name, matched, err := namedModRequest(strings.TrimSuffix(text, suffix[0]), openBesideStart, example)
	if !strings.HasSuffix(text, suffix[0]) || !matched || err != nil {
		w.notice = "Try “" + example + "”"
		return true
	}
	side := strings.ToLower(suffix[1] + suffix[2])
	if side == "beside" {
		side = "right"
	}
	selector := newDockMod(name, openBesideStart.FindStringSubmatch(text)[1])
	d := &dockIntent{selector: selector, source: w.active(), from: w.focus, to: -1, side: side, keyboard: true, request: w.draft.text()}
	for _, leaf := range w.layout.leaves() {
		d.stack = append(d.stack, dockTarget{leaf, leaf.Pane, w.binding(leaf)})
	}
	if plan := d.plan(w); plan.blocked != "" {
		w.notice = plan.blocked
		return true
	}
	w.pointer.dock = d
	return true
}

func newDockMod(name, kind string) *dockMod {
	schema := mod.FormCapabilities().SchemaVersion
	if strings.EqualFold(kind, "dashboard") {
		schema = mod.DashboardCapabilities().SchemaVersion
	}
	return &dockMod{name: name, schema: schema}
}

func (d dockIntent) openBesidePlan(w *workspace) dockPlan {
	e, problem := d.selector.resolve(w)
	if problem != "" {
		return dockPlan{blocked: problem}
	}
	leaves := w.layout.leaves()
	if d.source.Pane != "chat" || len(leaves) != len(d.stack) || w.focus != d.from || w.menu != "" || w.confirm != nil || w.zoom {
		return dockPlan{blocked: "Focus Chat and try again"}
	}
	order := make([]int, len(leaves))
	focus := d.from
	first := d.side == "above" || d.side == "left"
	if first {
		focus++
	}
	for i, n := range leaves {
		if d.stack[i] != (dockTarget{n, n.Pane, w.binding(n)}) {
			return dockPlan{blocked: "Pane changed · Try again"}
		}
		if w.showsDockMod(n, e) {
			return dockPlan{blocked: "Already open · Move Chat beside the existing pane"}
		}
		order[i] = i
		if i > d.from || i == d.from && first {
			order[i]++
		}
	}
	root := w.layout.dockingTree()
	split := root.leaves()[d.from]
	split.addMod(e.ID)
	if d.side == "above" || d.side == "below" {
		split.Split = "column"
	}
	if first {
		split.A, split.B = split.B, split.A
	}
	if root.validate(0) != nil {
		return dockPlan{blocked: "Layout limit reached"}
	}
	if len(root.tiles(w.frame.area, focus)) != len(order)+1 {
		return dockPlan{blocked: "Need more room for this Mod"}
	}
	return dockPlan{restore: order, root: root, focus: focus, temporary: true}
}
