package studio

import "errors"

func (w *workspace) replaceLayoutAgent(layout node, from, to string) (node, int, error) {
	if w.prefs.Panes["agent"].active() {
		return node{}, 0, errors.New("Restore the built-in Comparison pane first")
	}
	if from == to {
		return node{}, 0, errors.New("Choose a different agent")
	}
	installed := 0
	for _, p := range w.agents {
		if p.ID == from {
			return node{}, 0, errors.New("Choose an agent flagged by the layout check")
		}
		if p.ID == to {
			installed++
		}
	}
	if installed != 1 {
		return node{}, 0, errors.New("Choose one installed replacement agent")
	}
	doc, err := portableLayoutCopy(layout)
	if err != nil {
		return node{}, 0, err
	}
	// Each agent ID shares one session across all its panes.
	var target *node
	for _, n := range doc.Layout.leaves() {
		if n.Pane != "agent" {
			continue
		}
		if n.Agent == to || n.Agent == from && target != nil {
			return node{}, 0, errors.New("Two panes would share the same agent session")
		}
		if n.Agent == from {
			target = n
		}
	}
	if target == nil {
		return node{}, 0, errors.New("Choose a missing agent in this layout")
	}
	target.Agent = to
	if _, err := encodeLayoutDocument(doc.Name, doc.Layout); err != nil {
		return node{}, 0, err
	}
	return doc.Layout, 1, nil
}
