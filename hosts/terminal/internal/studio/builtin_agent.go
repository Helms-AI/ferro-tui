package studio

// The side transcript receives only the selected thread's display state.
// Context payloads, cancellation and provider details stay with the host.
type agentSnapshot struct {
	name, attachment string
	busy, failed     bool
	history, pending []turn
	start            int
	budget           historyBudget
}

func (s *agentThread) snapshot(name string, cols int) agentSnapshot {
	view := agentSnapshot{name: name, busy: s.cancel != nil, failed: s.failed != nil, history: s.history, start: s.start, budget: s.contextBudget}
	if view.busy {
		view.pending = append(view.pending, turn{who: "You", body: s.request.text})
	} else if item := s.nextRequest().context; item.body != "" {
		view.attachment = snapshotLabel(item.label, cols)
	}
	if s.live.Len() > 0 {
		view.pending = append(view.pending, turn{who: name, body: s.live.String()})
	}
	return view
}

func (w *workspace) paintAgent(p painter, r rect, n *node, focus bool) {
	s := w.parallel.session(n.Agent)
	state := n.local()
	view := s.snapshot(agentLabel(n.Agent), r.w-4)
	if finder := state.finder; finder != nil {
		defer finder.draw(p, r, focus)
		r.h--
	} else {
		r.h -= p.composer(r, &s.draft, "Ask "+view.name+"…", focus)
		r = w.composerInfo(p, r, n.Agent)
	}
	r = w.rateHint(p, r, n.Agent)
	if view.attachment != "" && r.h > 0 {
		p.line(r, r.h-1, view.attachment, p.Warning, p.Canvas, false)
		r.h--
	}
	choices := w.drawCompletions(p, r, focus)
	r.h -= choices
	view.draw(p, r, state, choices > 0)
}

func (s agentSnapshot) draw(p painter, r rect, state *paneState, completing bool) {
	if r.h <= 0 || completing && len(s.history) == 0 && !s.busy {
		return
	}
	if len(s.history) == 0 && !s.busy && !s.failed {
		p.line(r, 0, "Ask "+s.name+" for another perspective.", p.Text, p.Canvas, true)
		p.line(r, 2, "Only this agent receives your message.", p.Muted, p.Canvas, false)
		p.line(r, 3, "Use Chat for tools and edits.", p.Muted, p.Canvas, false)
		return
	}
	r = p.historyHint(r, s.budget, s.history[s.start:], s.busy)
	state.reading.rebase(s.budget.removed)
	p.transcript(r, state, s.history, s.pending, nil)
}
