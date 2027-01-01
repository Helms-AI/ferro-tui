package studio

import (
	"fmt"
	"path/filepath"
	"strings"
)

func (w *workspace) conversation(p painter, r rect, focused bool, state *paneState) {
	hint := "Ask about this project…"
	if w.provider().ID == "" {
		hint = "Offline · Try /check"
	}
	if finder := state.finder; finder != nil {
		defer finder.draw(p, r, focused)
		r.h--
	} else {
		r.h -= p.composer(r, &w.draft, hint, focused)
	}
	if state.finder == nil {
		r = w.composerInfo(p, r, w.provider().ID)
	}
	r = w.rateHint(p, r, w.provider().ID)
	if s := w.queueLine(r.w - 4); s != "" && r.h > 1 {
		p.line(r, r.h-1, s, p.Muted, p.Canvas, false)
		r.h--
	}
	if w.attachmentName != "" && r.h > 0 {
		label := w.attachmentName
		if isAgentAttachment(label) {
			label += " → " + w.agentName()
		}
		p.line(r, r.h-1, "+ "+label, p.Warning, p.Canvas, false)
		r.h--
	} else if w.chat.handoff.body != "" && w.chat.inFlight == nil && r.h > 0 {
		label := w.chat.handoff.label + " → " + w.agentName()
		p.line(r, r.h-1, snapshotLabel(label, r.w-4), p.Warning, p.Canvas, false)
		r.h--
	}
	choices := w.drawCompletions(p, r, focused)
	r.h -= choices
	if r.h <= 0 || choices > 0 && len(w.history) == 0 {
		return
	}
	if len(w.history) == 0 && len(w.chat.receipts) == 0 {
		y := max(0, (r.h-7)/2)
		p.line(r, y, "What are you working on?", p.Text, p.Canvas, true)
		if w.provider().ID == "" {
			p.line(r, y+1, "F5   Connect an agent in Settings", p.Muted, p.Canvas, false)
		} else {
			p.line(r, y+1, "Ask a question or propose an edit.", p.Muted, p.Canvas, false)
		}
		p.line(r, y+3, "/check    Find compiler errors", p.Text, p.Canvas, false)
		p.line(r, y+4, "/source   Attach the selected file", p.Text, p.Canvas, false)
		p.line(r, y+5, "/layout   Arrange your workspace", p.Text, p.Canvas, false)
		return
	}
	var pending []turn
	if w.live.Len() != 0 {
		pending = []turn{{who: w.agentName(), body: w.live.String()}}
	}
	r = p.historyHint(r, w.chat.contextBudget, w.history, w.chat.inFlight != nil)
	state.reading.rebase(w.chat.contextBudget.removed)
	p.transcript(r, state, w.history, pending, w.summarizeOperations, w.chat.receipts...)
}
func (w *workspace) summarizeOperations(body string) string {
	return fenced.ReplaceAllStringFunc(body, func(doc string) string {
		block := fenced.FindStringSubmatch(doc)
		switch block[1] {
		case "ferro-mod":
			return "Suggested " + w.modSummary(block[2])
		case "ferro-ui":
			if n, err := decodeLayout(block[2]); err == nil {
				var names []string
				for _, part := range n.leaves() {
					if part.Pane == "panel" {
						names = append(names, part.Title)
					} else {
						names = append(names, title(part.Pane))
					}
				}
				return "Workspace layout · " + strings.Join(names, " / ")
			}
		case "ferro-action":
			if c, ok := w.lookup(strings.TrimSpace(block[2])); ok && c.Risk != "private" {
				return "Suggested action · " + c.Label
			}
		}
		return doc
	})
}
func (w *workspace) stats(p painter, r rect) []line {
	provider := w.agentName()
	if id := w.provider().ID; id != "" && w.prefs.Models[id] != "" {
		provider += "  ·  " + w.configuredModel(id)
	}
	rows := []line{{filepath.Base(w.dir), p.Text, true}, {fmt.Sprintf("%d Ferro files", len(w.files)), p.Muted, false}, {}, {"Assistant", p.Text, true}, {provider, p.Muted, false}, {}}
	seen := map[string]bool{}
	ready := 0
	var tools []line
	for _, c := range w.commands {
		if c.Risk == "private" || c.Risk == "mod" || seen[c.Program] {
			continue
		}
		seen[c.Program] = true
		mark, fg := "– ", p.Quiet
		if w.ready[c.ID] {
			mark = "✓ "
			fg = p.Muted
			ready++
		}
		tools = append(tools, line{mark + c.Program, fg, false})
	}
	rows = append(rows, line{fmt.Sprintf("Tools  %d / %d", ready, len(seen)), p.Text, true})
	if r.h >= len(rows)+len(tools) {
		rows = append(rows, tools...)
	}
	if ready < len(seen) {
		rows = append(rows, line{}, line{"Run ferro-tui setup", p.Warning, false})
	}
	return rows
}
func (w *workspace) content(p painter, r rect, kind string) []line {
	var rows []line
	block := func(text, fg string) {
		for _, s := range wrap(text, r.w-4) {
			color := fg
			if kind == "review" {
				if strings.HasPrefix(s, "+") {
					color = p.Good
				} else if strings.HasPrefix(s, "-") {
					color = p.Danger
				}
			}
			rows = append(rows, line{s, color, false})
		}
	}
	switch kind {
	case "status":
		return w.stats(p, r)
	case "source":
		if len(w.files) == 0 {
			block("Open a project containing .ferro files.", p.Muted)
			break
		}
		rows, _ = sourceLines(p, r, w.source, 0)
	case "output":
		return w.outputSnapshot().lines(p, r)
	case "review":
		if w.proposal.kind == "" {
			block("No pending proposal. Ask for a change, an action or a new layout in Chat.", p.Muted)
			break
		}
		switch w.proposal.kind {
		case "ferro-mod":
			block(w.modSummary(w.proposal.body), p.Text)
			block("F6 to edit inputs and review", p.Muted)
		case "ferro-ui":
			n, _ := decodeLayout(w.proposal.body)
			var visit func(node, string)
			visit = func(n node, pad string) {
				if n.Split != "" {
					label := "Side by side"
					if n.Split == "column" {
						label = "Stacked"
					}
					block(fmt.Sprintf("%s%s · %d / %d", pad, label, n.Ratio, 100-n.Ratio), p.Text)
					visit(*n.A, pad+"  ")
					visit(*n.B, pad+"  ")
					return
				}
				if n.Pane == "panel" {
					block(pad+n.Title, p.Text)
					for _, item := range n.Items {
						summary := "AI note · " + item.Label + "  " + item.Value
						if item.Binding != "" {
							summary = item.Binding.title() + " · Live data"
						} else if item.Action != "" {
							c, _ := w.lookup(item.Action)
							summary = c.Label + " · Action"
						}
						block(pad+"  "+summary, p.Muted)
					}
				} else {
					block(pad+title(n.Pane), p.Muted)
				}
			}
			visit(n, "")
		case "ferro-action":
			c, _ := w.lookup(w.proposal.body)
			block(c.Label, p.Text)
			block(c.Detail, p.Muted)
			block(c.Program+" "+strings.Join(c.Args, " "), p.Text)
		default:
			block(w.proposal.body, p.Text)
		}
	}
	return rows
}
func (w *workspace) drawTile(p painter, t tile) {
	r := t.rect
	focus := t.index == w.focus
	kind := t.pane.Pane
	t.pane.local().citations = nil
	p.fill(r, p.Canvas)
	h := title(kind)
	switch kind {
	case "chat":
		if w.provider().ID != "" && width(h+"    /details") <= r.w-4 {
			h += "    /details"
		}
	case "mod":
		h = w.modTitle(t.pane.Mod)
	case "agent":
		h = w.parallelTitle(t.pane.Agent, r.w-4)
	case "source":
		h = w.sourceTitle(t.pane.local())
	case "output":
		h = w.outputSnapshot().title()
	case "panel":
		h = t.pane.Title
	}
	if w.binding(t.pane).active() {
		h = title(kind)
		if e := w.boundDashboard(t.pane); e != nil {
			h = e.Title
		}
	}
	header := rect{r.x, r.y, r.w, 1}
	p.fill(header, p.Rail)
	fg := p.Muted
	if focus {
		fg = p.Text
		p.text(r.x, r.y, 1, "▌", p.Focus, p.Rail, true)
	}
	p.line(header, 0, h, fg, p.Rail, true)
	r.y += 2
	r.h -= 2
	if w.binding(t.pane).active() {
		w.drawBound(p, r, t.pane, focus)
		return
	}
	if c, ok := contribution(kind); ok {
		c.draw(w, p, r, t.pane, focus)
		return
	}
	switch kind {
	case "chat":
		w.conversation(p, r, focus, t.pane.local())
	case "mod":
		w.drawModForm(p, r, t.pane, focus)
	case "agent":
		w.drawAgent(p, r, t.pane, focus)
	case "source":
		w.drawSource(p, r, t.pane.local())

	case "files":
		if len(w.files) == 0 {
			p.line(r, 0, "No Ferro files", p.Muted, p.Canvas, false)
			return
		}
		rows := make([]option, len(w.files))
		for i, name := range w.files {
			rows[i].label = name
		}
		p.list(r, rows, w.file, focus)

	default:
		s := t.pane.local()
		s.scroll = p.lines(r, w.content(p, r, kind), s.scroll, false)
	}
}
