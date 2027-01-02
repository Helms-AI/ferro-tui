package studio

import "strings"

type agentReply struct {
	body, id, question, author string
	pane                       *node
	thread                     *agentThread
	n, start                   int
}

// Read only the current pair. Never fall back to an earlier comparison or
// create an agent session while deciding which actions to show.
func (w *workspace) selectedAgentReply() (agentReply, bool) {
	return w.agentPaneReply(w.active())
}
func (w *workspace) agentPaneReply(pane *node) (agentReply, bool) {
	if pane.Pane != "agent" || pane.Agent == "" || w.binding(pane).active() {
		return agentReply{}, false
	}
	s := w.parallel.threads[pane.Agent]
	if s == nil || s.cancel != nil || s.stopped || s.failed != nil || s.retry != nil || len(s.draft.runes) != 0 {
		return agentReply{}, false
	}
	n := len(s.history)
	if s.start < 0 || s.start > n-2 {
		return agentReply{}, false
	}
	q, a := &s.history[n-2], &s.history[n-1]
	if q.who != "You" || a.who != agentLabel(pane.Agent) || q.incomplete || a.incomplete ||
		strings.TrimSpace(q.body) == "" || strings.TrimSpace(a.body) == "" {
		return agentReply{}, false
	}
	if r := a.report; r != nil && (!r.side || r.state != requestComplete ||
		r.details.ProviderID != "" && r.details.ProviderID != pane.Agent) {
		return agentReply{}, false
	}
	return agentReply{pane: pane, thread: s, id: pane.Agent, n: n, start: s.start,
		question: q.body, author: a.who, body: a.body}, true
}
