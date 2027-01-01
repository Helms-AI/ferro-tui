package studio

import (
	"maps"
	"slices"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

// Only host-owned names and phases belong in this cross-conversation view.
func (w *workspace) drawAgentStatus(p painter, r rect) {
	counts := w.requestCounts()
	p.line(r, 0, agentStatusMenu, p.Text, p.Canvas, true)
	p.line(r, 1, counts.label(), p.Muted, p.Canvas, false)
	room := r.w - 4
	var rows []line
	add := func(text, color string) {
		for _, part := range wrap(text, room) {
			rows = append(rows, line{part, color, false})
		}
	}
	now := time.Now()
	request := func(role, id string, phase agent.Activity, stopped bool, started time.Time) {
		name := "Agent"
		switch id {
		case "codex", "claude", "ollama":
			name = agentLabel(id)
		}
		heading := role + " · " + name
		detail := activityLabel(phase, stopped)
		if !started.IsZero() {
			detail += " · " + max(0, now.Sub(started)).Round(time.Second).String()
		}
		if full := heading + " · " + detail; width(full) <= room {
			add(full, p.Text)
		} else {
			add(heading, p.Text)
			add(detail, p.Muted)
		}
	}
	if ctx := w.chat.ctx; ctx != nil {
		id := w.details.ProviderID
		if id == "" {
			id = w.prefs.Agent
		}
		request("Chat", id, w.activity, ctx.Err() != nil, w.started)
	}
	for _, id := range slices.Sorted(maps.Keys(w.parallel.threads)) {
		thread := w.parallel.threads[id]
		if thread.cancel != nil {
			request("Side", id, thread.activity, thread.stopped, thread.started)
		}
	}
	if counts.active == 0 && counts.stopping == 0 {
		add("Start a Chat or use F8 to open Agents.", p.Text)
	}
	w.scroll = p.lines(rect{r.x, r.y + 2, r.w, max(0, r.h-2)}, rows, max(0, w.scroll), false)
}
