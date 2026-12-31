package studio

import "slices"

// Check both splits on a disposable tree. A failed Output split must never
// leave a new Mod pane, overwrite its fields or consume the pending review.
func (w *workspace) roomForChatMod(r *chatModReview, action string) bool {
	layout := w.layout.clone()
	panes := layout.leaves()
	i := slices.IndexFunc(panes, func(n *node) bool { return n.Mod == r.entry.ID })
	var target *node
	if i < 0 {
		target = panes[w.focus].addMod(r.entry.ID)
	} else {
		target = panes[i]
	}
	if action != "render" && !slices.ContainsFunc(panes, func(n *node) bool { return n.Pane == "output" }) {
		target.divide("column", "output")
	}
	if layout.validate(0) == nil {
		return true
	}
	r.issue = "Close a pane · Esc, Ctrl+W, F6"
	w.menuAt("Review")
	return false
}
