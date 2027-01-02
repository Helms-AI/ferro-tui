package studio

import (
	"fmt"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

type draftReviewResults struct {
	recipients       []agent.Provider
	selected, scroll int
	page             int
}

func (r *draftReviewResults) busy(w *workspace) bool {
	for _, provider := range r.recipients {
		if s := w.parallel.threads[provider.ID]; s != nil && s.cancel != nil {
			return true
		}
	}
	return false
}

func (r *draftReviewResults) draw(w *workspace, p painter) {
	if len(r.recipients) == 0 {
		return
	}
	provider := r.recipients[r.selected]
	s := w.parallel.threads[provider.ID]
	area := rect{0, 0, p.w, p.h}
	room := p.w - 4
	name := provider.Name
	if name == "" {
		name = agentLabel(provider.ID)
	}
	if len(r.recipients) > 1 {
		name = fmt.Sprintf("%d/%d · %s", r.selected+1, len(r.recipients), name)
	}
	body, status := "", "No result"
	running := s != nil && s.cancel != nil
	switch {
	case running:
		body = s.live.String()
		status = activityLabel(s.activity, s.stopped)
	case s != nil && len(s.history) > s.start:
		last := s.history[len(s.history)-1]
		if last.who == agentLabel(provider.ID) {
			body, status = last.body, "Complete"
			if last.incomplete {
				status = "Interrupted"
			}
		}
	case s != nil && s.stopped:
		status = "Canceled"
	}
	heading := fit(name, room-width(status)-3) + " · " + status
	if width("Draft review · "+heading) <= room {
		heading = "Draft review · " + heading
	}
	p.line(area, 0, heading, p.Text, p.Canvas, true)
	r.page = max(1, p.h-4)
	r.scroll = p.markdown(rect{0, 1, p.w, p.h - 3}, body, r.scroll)
	if w.notice != "" {
		p.line(area, p.h-2, fit(w.notice, room), p.Warning, p.Canvas, false)
	}
	foot := "Esc Back"
	if running {
		foot = "Ctrl+C Stop"
		if s.stopped {
			foot = "Stopping…"
		}
	} else if r.busy(w) {
		foot = "Review in progress"
	}
	if len(r.recipients) > 1 {
		foot = "Tab Switch  " + foot
	}
	if width(foot+"  ↑↓ Scroll  PgUp/PgDn Page") <= room {
		foot += "  ↑↓ Scroll  PgUp/PgDn Page"
	} else if width(foot+"  ↑↓ Scroll") <= room {
		foot += "  ↑↓ Scroll"
	}
	bottom := rect{0, p.h - 1, p.w, 1}
	p.fill(bottom, p.Rail)
	p.line(bottom, 0, foot, p.Text, p.Rail, false)
}

func (r *draftReviewResults) key(w *workspace, k *tcell.EventKey) bool {
	if len(r.recipients) == 0 {
		return k.Key() == tcell.KeyEscape
	}
	w.notice = ""
	switch k.Key() {
	case tcell.KeyEscape:
		if !r.busy(w) {
			return true
		}
		w.notice = "Wait for reviews or stop each one"
	case tcell.KeyCtrlC:
		if s := w.parallel.threads[r.recipients[r.selected].ID]; s != nil && s.cancel != nil && !s.stopped {
			s.stop()
		}
	case tcell.KeyTab, tcell.KeyBacktab:
		if n := len(r.recipients); n > 1 {
			step := 1
			if k.Key() == tcell.KeyBacktab {
				step = -1
			}
			r.selected = (r.selected + n + step) % n
			r.scroll = 0
		}
	case tcell.KeyDown:
		r.scroll++
	case tcell.KeyUp:
		r.scroll = max(0, r.scroll-1)
	case tcell.KeyPgDn:
		r.scroll += max(1, r.page)
	case tcell.KeyPgUp:
		r.scroll = max(0, r.scroll-max(1, r.page))
	}
	return false
}
