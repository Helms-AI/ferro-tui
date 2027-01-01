package studio

import "strings"

func (w *workspace) paintChat(p painter, r rect, n *node, focus bool) {
	w.conversation(p, r, focus, n.local())
}
func (w *workspace) presentationOptions() []option {
	label, nextStyle := "Comfortable", "compact"
	if w.prefs.ChatStyle == "compact" {
		label, nextStyle = "Compact", ""
	}
	return []option{{"Chat spacing", label, func() {
		next := w.prefs
		next.ChatStyle = nextStyle
		if err := next.save(w.config); err != nil {
			w.notice = "Could not save Chat spacing"
			return
		}
		w.prefs = next
	}}}
}
func (w *workspace) conversation(p painter, r rect, focused bool, state *paneState) {
	hint := "Ask about this project…"
	if w.provider().ID == "" {
		hint = "Offline · Try /check"
	}
	if finder := state.finder; finder != nil {
		defer finder.draw(p, r, focused)
		r.h--
	} else {
		r.h -= p.chatComposer(w.prefs.ChatStyle == "compact", r, &w.draft, hint, focused)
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
	p.chatTranscript(w.prefs.ChatStyle == "compact", r, state, w.history, pending, w.summarizeOperations, w.chat.receipts...)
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
