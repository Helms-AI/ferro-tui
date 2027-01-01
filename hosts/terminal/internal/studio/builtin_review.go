package studio

import (
	"fmt"
	"strings"
)

// Resolve proposed actions and bindings to display text before rendering.
// Neither the pane nor the Review menu receives an executable callback.
type reviewBlock struct {
	text  string
	muted bool
}
type reviewSnapshot []reviewBlock

func (w *workspace) reviewSnapshot() reviewSnapshot {
	var blocks reviewSnapshot
	block := func(text string, muted bool) {
		blocks = append(blocks, reviewBlock{text, muted})
	}
	if w.proposal.kind == "" {
		block("No pending proposal. Ask for a change, an action or a new layout in Chat.", true)
		return blocks
	}
	switch w.proposal.kind {
	case "ferro-mod":
		block(w.modSummary(w.proposal.body), false)
		block("F6 to edit inputs and review", true)
	case "ferro-ui":
		n, _ := decodeLayout(w.proposal.body)
		var visit func(node, string)
		visit = func(n node, pad string) {
			if n.Split != "" {
				label := "Side by side"
				if n.Split == "column" {
					label = "Stacked"
				}
				block(fmt.Sprintf("%s%s · %d / %d", pad, label, n.Ratio, 100-n.Ratio), false)
				visit(*n.A, pad+"  ")
				visit(*n.B, pad+"  ")
				return
			}
			if n.Pane == "panel" {
				block(pad+n.Title, false)
				for _, item := range n.Items {
					summary := "AI note · " + item.Label + "  " + item.Value
					if item.Binding != "" {
						summary = item.Binding.title() + " · Live data"
					} else if item.Action != "" {
						c, _ := w.lookup(item.Action)
						summary = c.Label + " · Action"
					}
					block(pad+"  "+summary, true)
				}
			} else {
				block(pad+title(n.Pane), true)
			}
		}
		visit(n, "")
	case "ferro-action":
		c, _ := w.lookup(w.proposal.body)
		block(c.Label, false)
		block(c.Detail, true)
		block(c.Program+" "+strings.Join(c.Args, " "), false)
	default:
		block(w.proposal.body, false)
	}
	return blocks
}

func (s reviewSnapshot) lines(p painter, r rect) []line {
	var rows []line
	for _, block := range s {
		for _, text := range wrap(block.text, r.w-4) {
			color := p.Text
			switch {
			case strings.HasPrefix(text, "+"):
				color = p.Good
			case strings.HasPrefix(text, "-"):
				color = p.Danger
			case block.muted:
				color = p.Muted
			}
			rows = append(rows, line{text, color, false})
		}
	}
	return rows
}

func (w *workspace) paintReview(p painter, r rect, n *node, _ bool) {
	state := n.local()
	state.scroll = p.lines(r, w.reviewSnapshot().lines(p, r), state.scroll, false)
}
