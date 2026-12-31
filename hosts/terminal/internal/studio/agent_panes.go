package studio

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

// Each provider has one side conversation for this workspace session. Only
// the primary Chat can create actionable proposals.
type agentThread struct {
	draft   editor
	history []turn
	live    strings.Builder
	cancel  context.CancelFunc
	stopped bool
}
type agentEvent struct {
	id    string
	chunk string
	done  bool
	err   error
}
type agentStream func(context.Context, agent.Request, func(string)) error
type agentPanes struct {
	threads map[string]*agentThread
	stream  agentStream
	events  chan agentEvent
}

func (a *agentPanes) session(id string) *agentThread {
	if a.threads == nil {
		a.threads = make(map[string]*agentThread)
		a.events = make(chan agentEvent, 128)
	}
	if a.threads[id] == nil {
		a.threads[id] = &agentThread{}
	}
	return a.threads[id]
}
func (s *agentThread) stop() {
	if s.cancel != nil {
		s.stopped = true
		s.cancel()
	}
}
func (a *agentPanes) stop() {
	for _, s := range a.threads {
		s.stop()
	}
}
func (a *agentPanes) busy() bool {
	for _, s := range a.threads {
		if s.cancel != nil {
			return true
		}
	}
	return false
}
func (a *agentPanes) receive(e agentEvent) {
	s := a.threads[e.id]
	if s == nil || s.cancel == nil {
		return
	}
	if !e.done {
		if !s.stopped {
			s.live.WriteString(e.chunk)
		}
		return
	}
	s.cancel()
	s.cancel = nil
	answer := s.live.String()
	s.live.Reset()
	switch {
	case s.stopped:
		answer = "Canceled"
	case e.err != nil:
		answer = e.err.Error()
	}
	s.history = append(s.history, turn{agentLabel(e.id), answer})
}
func agentLabel(id string) string {
	switch id {
	case "claude":
		return "Claude Code"
	case "codex":
		return "Codex"
	default:
		return "Ollama"
	}
}
func (w *workspace) parallelTitle(id string) string {
	name := agentLabel(id)
	if s := w.parallel.threads[id]; s != nil && s.cancel != nil {
		return name + " · Working"
	}
	return name + " · Read only"
}
func (w *workspace) chooseAgents() {
	w.menuAt("")
	if len(w.agents) == 0 {
		w.notice = "No installed agents · Check PATH or Ollama model"
		return
	}
	w.menuAt("Agents")
}
func (w *workspace) compareAgents() {
	w.menuAt("")
	if len(w.agents) == 0 {
		return
	}
	if w.name != "" {
		w.prefs.Layouts[w.name] = w.layout.clone()
	}
	axis := "row"
	if w.frame.area.w < len(w.agents)*61-1 {
		axis = "column"
	}
	layout := node{Pane: "agent", Agent: w.agents[len(w.agents)-1].ID}
	for i := len(w.agents) - 2; i >= 0; i-- {
		rest := layout
		ratio := 100 / (len(w.agents) - i)
		if axis == "column" && i == 0 && len(w.agents) == 3 && w.frame.area.w >= 121 {
			axis, ratio = "row", 50
		}
		layout = node{Split: axis, Ratio: ratio, A: &node{Pane: "agent", Agent: w.agents[i].ID}, B: &rest}
	}
	w.layout, w.focus, w.name, w.zoom = layout, 0, "", false
	w.notice = "Read only · Each agent has a separate conversation"
}
func (w *workspace) agentAction(id string) string {
	if s := w.parallel.threads[id]; s != nil && s.cancel != nil {
		return "Working"
	}
	for _, n := range w.layout.leaves() {
		if n.Agent == id {
			return "Focus"
		}
	}
	return "Open beside"
}
func (w *workspace) openAgent(p agent.Provider) {
	w.menuAt("")
	for i, n := range w.layout.leaves() {
		if n.Agent == p.ID {
			w.focus = i
			return
		}
	}
	n := w.active()
	backup := *n
	n.divide("row", "agent")
	n.B.Agent = p.ID
	if w.layout.validate(0) != nil {
		*n = backup
		w.notice = "Layout limit reached"
		return
	}
	w.focus++
	w.zoom = false
	w.remember()
}
func (w *workspace) agentKey(k *tcell.EventKey) {
	id := w.active().Agent
	s := w.parallel.session(id)
	switch {
	case k.Key() == tcell.KeyEnter && k.Modifiers()&tcell.ModAlt == 0:
		w.sendToAgent(id, s)
	case k.Key() == tcell.KeyUp:
		s.draft.vertical(-1)
	case k.Key() == tcell.KeyDown:
		s.draft.vertical(1)
	case k.Key() == tcell.KeyCtrlN || k.Key() == tcell.KeyEnter || k.Key() == tcell.KeyRune && k.Rune() == 'm' && k.Modifiers() == tcell.ModCtrl|tcell.ModAlt:
		if !s.draft.insert('\n') {
			w.notice = "Message limit · 16,384 characters"
		}
	default:
		s.draft.edit(k)
	}
}
func (w *workspace) sendToAgent(id string, s *agentThread) {
	text := strings.TrimSpace(s.draft.text())
	if text == "" {
		return
	}
	if s.cancel != nil {
		w.notice = "Wait for this agent or press Esc"
		return
	}
	if text == "/new" {
		s.history = nil
		s.draft.set("")
		return
	}
	idx := slices.IndexFunc(w.agents, func(p agent.Provider) bool { return p.ID == id })
	if idx < 0 {
		w.notice = "Agent unavailable · F8 to choose another"
		return
	}
	var prompt strings.Builder
	prompt.WriteString("You are a read-only reviewer in Ferro TUI. Do not execute project code, read secrets or change files. Give advice in plain text.\n")
	budget, start := 32000, len(s.history)
	for start > 0 && len(s.history[start-1].body) <= budget {
		start--
		budget -= len(s.history[start].body)
	}
	for _, h := range s.history[start:] {
		fmt.Fprintf(&prompt, "%s:\n%s\n", h.who, h.body)
	}
	fmt.Fprintf(&prompt, "User:\n%s\n", text)
	req := agent.Request{Provider: w.agents[idx], Dir: w.dir, Prompt: prompt.String(), Model: w.prefs.Models[id]}
	if id != "ollama" && w.prefs.Effort != "Default" {
		req.Effort = strings.ToLower(w.prefs.Effort)
	}
	s.history = append(s.history, turn{"You", text})
	if len(s.history) > 29 {
		s.history = slices.Clone(s.history[len(s.history)-29:])
	}
	s.draft.set("")
	s.stopped = false
	w.active().local().scroll = 0
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	stream, events := w.parallel.stream, w.parallel.events
	if stream == nil {
		stream = agent.Stream
	}
	go func() {
		err := stream(ctx, req, func(chunk string) {
			select {
			case events <- agentEvent{id: id, chunk: chunk}:
			case <-ctx.Done():
			}
		})
		events <- agentEvent{id: id, done: true, err: err}
	}()
}
func (w *workspace) drawAgent(p painter, r rect, n *node, focused bool) {
	s := w.parallel.session(n.Agent)
	r.h -= p.composer(r, &s.draft, "Ask "+agentLabel(n.Agent)+"…", focused)
	if r.h > 2 {
		r.h--
	}
	if len(s.history) == 0 {
		p.line(r, 0, "Ask "+agentLabel(n.Agent)+" for another perspective.", p.Text, p.Canvas, true)
		p.line(r, 2, "Only this agent receives your message.", p.Muted, p.Canvas, false)
		p.line(r, 3, "Use Chat for tools and edits.", p.Muted, p.Canvas, false)
		return
	}
	var rows []line
	add := func(h turn) {
		fg := p.Good
		if h.who == "You" {
			fg = p.Muted
		}
		rows = append(rows, line{h.who, fg, true})
		for _, text := range wrap(h.body, r.w-4) {
			rows = append(rows, line{text, p.Text, false})
		}
		rows = append(rows, line{})
	}
	for _, h := range s.history {
		add(h)
	}
	if s.live.Len() > 0 {
		add(turn{agentLabel(n.Agent), s.live.String()})
	}
	state := n.local()
	state.scroll = p.lines(r, rows, state.scroll, true)
}
