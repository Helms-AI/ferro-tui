package studio

// A proposal and its file snapshot travel together until the user chooses
// which one to keep. Reopening a patch here could bless an intervening edit.
type chatProposal struct {
	proposal
	action  *chatModReview
	pending *hunkReview
}

func (w *workspace) proposalLabel(p proposal, pending *hunkReview) string {
	if p.kind == "ferro-mod" {
		return w.modSummary(p.body)
	}
	if pending != nil {
		return "edit to " + pending.review.Path()
	}
	if p.kind == "ferro-action" {
		if c, ok := w.lookup(p.body); ok {
			return "action “" + c.Label + "”"
		}
	}
	return "layout"
}

func (w *workspace) offerProposal(next *chatProposal, allowAuto bool) {
	install := func() {
		w.chat.action = next.action
		w.proposal, w.edits.pending = next.proposal, next.pending
		if w.menu == "Review" {
			w.menuAt("Review")
		}
		w.notice = ""
	}
	if w.proposal.kind != "" {
		current := w.proposalLabel(w.proposal, w.edits.pending)
		incoming := w.proposalLabel(next.proposal, next.pending)
		w.ask("Replace the pending "+current+" with a new "+incoming+"? The new proposal will wait for review.", install)
		return
	}
	install()
	if allowAuto && next.kind == "diff" && w.prefs.Mode == "Auto edit" {
		w.accept()
	}
}
