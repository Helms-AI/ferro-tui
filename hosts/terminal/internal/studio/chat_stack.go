package studio

import (
	"regexp"
	"strings"
)

var chatStackPhrase = regexp.MustCompile(`(?i)^(?:please +)?move +(?:the +)?chat +(?:pane +)?to +the +(left|right) +and +put +(?:the +)?(?:diagnostics|output) +(?:below|underneath|under) +it\.?$`)

func (w *workspace) previewChatStack(text string) bool {
	m := chatStackPhrase.FindStringSubmatch(strings.TrimSpace(text))
	if m == nil {
		return false
	}
	if w.active().Pane != "chat" || w.menu != "" || w.confirm != nil || w.pointer.dock != nil || w.zoom {
		w.notice = "Focus Chat and show the other panes first"
		return true
	}
	d := &dockIntent{source: w.active(), from: w.focus, to: -1, side: strings.ToLower(m[1]), keyboard: true, request: w.draft.text()}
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

// Retain the other panes as one subtree. A newly opened Output has no
// position in the old tree, so undo drops only that extra view.
func (d dockIntent) stackPlan(w *workspace) dockPlan {
	leaves := w.layout.leaves()
	if len(d.stack) != len(leaves) || w.focus != d.from || w.menu != "" || w.confirm != nil || w.zoom {
		return dockPlan{blocked: "Layout changed · Try again"}
	}
	if w.prefs.Panes["output"].active() {
		return dockPlan{blocked: "Restore built-in Output in F5 first"}
	}
	output := -1
	for i, n := range leaves {
		if d.stack[i] != (dockTarget{n, n.Pane, w.binding(n)}) {
			return dockPlan{blocked: "Pane changed · Try again"}
		}
		if n.Pane == "output" {
			if output >= 0 {
				return dockPlan{blocked: "Choose a layout with one Output pane"}
			}
			output = i
		}
	}
	if len(leaves) == 1 || len(leaves) == 2 && output >= 0 {
		return dockPlan{blocked: "Show another pane beside Chat and Output"}
	}
	chat, out := *leaves[d.from], node{Pane: "output"}
	if output >= 0 {
		out = *leaves[output]
	}
	rest := w.layout.dockingTree()
	for i := len(leaves) - 1; i >= 0; i-- {
		if i == d.from || i == output {
			rest.close(i)
		}
	}
	stack := node{Split: "column", Ratio: 60, A: &chat, B: &out}
	root := node{Split: "row", Ratio: 50, A: &stack, B: &rest}
	focus, other := 0, 2
	if d.side == "right" {
		root.A, root.B = root.B, root.A
		focus, other = len(rest.leaves()), 0
	}
	if root.validate(0) != nil {
		return dockPlan{blocked: "Layout limit reached"}
	}
	if len(root.tiles(w.frame.area, focus)) != len(root.leaves()) {
		return dockPlan{blocked: "Need more room for Chat and Output"}
	}
	order := make([]int, len(leaves))
	for i := range order {
		switch i {
		case d.from:
			order[i] = focus
		case output:
			order[i] = focus + 1
		default:
			order[i] = other
			other++
		}
	}
	return dockPlan{root: root, focus: focus, restore: order}
}
