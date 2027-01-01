package studio

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const (
	queuedNotice = "Queued · Ctrl+Y to edit"
	pausedNotice = "Added to paused queue"
)

// A paused queue needs an explicit resume. Waiting for a read-only view
// defers one already-authorized send and never clears a pause.
type queueControl struct {
	cause    string
	waiting  bool
	editing  *followupEdit
	priority *queueSelection
}

func (c *chatRecovery) holdQueue(reason string) {
	c.held, c.waiting, c.cause = true, false, reason
}
func (c *chatRecovery) releaseQueue() {
	c.held, c.waiting, c.cause = false, false, ""
}

func (w *workspace) queueCommand(arg string) {
	if len(w.chat.queue) == 0 {
		w.draft.set("")
		w.notice = "No queued follow-ups"
		return
	}
	if w.chat.priority != nil {
		w.notice = "Stopping reply · Esc to cancel send"
		return
	}
	switch arg {
	case "":
		w.draft.set("")
		if len(w.chat.queue) == 1 {
			w.editFollowup(0)
		} else {
			w.menuAt(queueMenu)
		}
	case "list":
		w.draft.set("")
		w.menuAt(queueMenu)
	case "pause":
		w.draft.set("")
		w.pauseQueue()
	case "resume":
		w.draft.set("")
		w.resumeQueue()
	default:
		action, number, _ := strings.Cut(arg, " ")
		index := 1
		if number != "" {
			index, _ = strconv.Atoi(strings.TrimSpace(number))
		}
		if action != "now" || index < 1 || index > len(w.chat.queue) {
			w.notice = "Use /queue list, pause, resume or now 1"
			return
		}
		w.draft.set("")
		w.sendSelected(index - 1)
	}
}

func (w *workspace) queueFollowup(text string) {
	c := &w.chat
	if c.inFlight == nil || c.ctx == nil {
		w.notice = "Finish the active task first"
		return
	}
	if c.priority != nil || c.ctx.Err() != nil {
		w.notice = "Stopping reply · Wait to send"
		return
	}
	if w.attachment != "" || strings.HasPrefix(strings.TrimSpace(w.draft.text()), "/") || hasFileRefs(text) {
		w.notice = "Send commands and file context after this reply"
		return
	}
	if len(c.queue) >= 8 {
		w.notice = "Queue full · /queue to edit"
		return
	}
	p := w.provider()
	c.queue = append(c.queue, followUp{text, p, w.configuredModel(p.ID), w.prefs.Mode, w.prefs.requestEffort(p.ID)})
	w.draft.set("")
	if c.held {
		w.notice = pausedNotice
	} else {
		w.notice = queuedNotice
	}
}

func (w *workspace) pauseQueue() {
	w.chat.holdQueue("manual")
}

func (w *workspace) canManageQueue() bool {
	c := &w.chat
	return len(c.queue) > 0 && c.priority == nil && c.editing == nil
}

// All automatic sends, including a confirmed interruption, pass this
// check immediately before delivery. No temporary UI state grants consent.
func (w *workspace) queueBlock(q followUp) string {
	c := &w.chat
	switch {
	case c.editing != nil:
		return "editing follow-up"
	case w.attachment != "":
		return "new attachment"
	case w.pasting:
		return "paste in progress"
	case w.draft.text() != "":
		return "unsent draft"
	case w.busy != "" && (c.ctx == nil || c.ctx.Err() != nil):
		return "task in progress"
	case w.menu != "" && w.menu != queueMenu && !w.readingMenu(w.menu):
		return "menu open"
	}
	return w.followupChange(q)
}

func (w *workspace) followupChange(q followUp) string {
	switch {
	case w.confirm != nil || w.chat.deferred != nil || w.proposal.kind != "":
		return "review pending"
	case q.provider.ID == "" || q.provider != w.provider():
		return "provider changed"
	case q.model != w.configuredModel(q.provider.ID):
		return "model changed"
	case q.effort != w.prefs.requestEffort(q.provider.ID):
		return "effort changed"
	case q.mode != w.prefs.Mode:
		return "edit policy changed"
	}
	return ""
}

func (w *workspace) resumeQueue() {
	c := &w.chat
	if c.priority != nil || len(c.queue) == 0 {
		return
	}
	for _, q := range c.queue {
		if reason := w.queueBlock(q); reason != "" {
			c.holdQueue(reason)
			w.notice = "Paused · " + reason
			return
		}
	}
	c.releaseQueue()
	if w.menu == queueMenu {
		w.menuAt("")
	}
	if w.busy != "" {
		w.notice = "Queue resumes after this reply"
		return
	}
	w.advanceQueue(true)
}

func (w *workspace) readingMenu(menu string) bool {
	return menu == layoutMapMenu || menu == layoutCheckMenu || menu == agentStatusMenu || menu == detailsMenu || menu == "Shortcuts" ||
		(menu == dashboardInspector && w.mods.inspection.back == "")
}

func (w *workspace) dismissMenuTo(back string) {
	resume := w.chat.waiting && w.readingMenu(w.menu) && back == ""
	w.chat.waiting = false
	w.menuAt(back)
	if resume {
		w.advanceQueue(true)
	}
}

func (w *workspace) advanceQueue(ok bool) {
	if w.notice == queuedNotice || w.notice == pausedNotice {
		w.notice = ""
	}
	c := &w.chat
	if send := c.priority; send != nil {
		c.priority = nil
		if !ok && send.matches(c.queue) && w.menu == "" {
			if cause := w.queueBlock(send.item); cause != "" {
				c.holdQueue(cause)
				return
			}
			c.holdQueue("sent correction")
			w.dispatchFollowup(send.index)
		} else {
			c.holdQueue("review send again")
		}
		return
	}
	if c.editing != nil {
		c.holdQueue("editing follow-up")
		return
	}
	if len(c.queue) == 0 || c.held {
		return
	}
	if !ok {
		c.holdQueue("interrupted")
		return
	}
	if reason := w.queueBlock(c.queue[0]); reason != "" {
		c.holdQueue(reason)
		return
	}
	if w.readingMenu(w.menu) {
		c.waiting = true
		return
	}
	if w.menu != "" {
		c.holdQueue("menu open")
		return
	}
	w.dispatchFollowup(0)
}

func (w *workspace) dispatchFollowup(index int) {
	c := &w.chat
	q := c.queue[index]
	c.queue = slices.Delete(c.queue, index, index+1)
	if len(c.queue) == 0 {
		c.releaseQueue()
	}
	w.draft.set(q.text)
	w.send(q.text)
}

func (w *workspace) queuedHint() string {
	c := &w.chat
	if len(c.queue) == 0 {
		return ""
	}
	if c.priority != nil {
		return "Stopping reply · Esc cancels send"
	}
	if c.held {
		if c.cause == "manual" {
			return fmt.Sprintf("Paused %d · /queue resume", len(c.queue))
		}
		return fmt.Sprintf("Paused %d · %s · /queue resume", len(c.queue), c.cause)
	}
	return fmt.Sprintf("Queued %d · /queue · %s", len(c.queue), strings.Join(strings.Fields(c.queue[0].text), " "))
}

func (w *workspace) queueLine(cols int) string {
	c := &w.chat
	line := w.queuedHint()
	if width(line) <= cols {
		return line
	}
	state := "Queued"
	if c.priority != nil {
		state = "Stopping"
	} else if c.held {
		state = "Paused"
		short := "Paused  " + c.cause + "  /queue"
		if width(short) <= cols {
			return short
		}
	}
	status := fmt.Sprintf("%s %d · /queue", state, len(c.queue))
	if width(status) <= cols {
		return status
	}
	if width(state) <= cols {
		return state
	}
	return ""
}

func (w *workspace) queueStatus() string {
	if !w.canManageQueue() || w.choice < 0 || w.choice >= len(w.chat.queue) {
		return ""
	}
	action := "p Pause"
	if w.chat.held {
		action = "p Resume"
	}
	if cause := w.queueBlock(w.chat.queue[w.choice]); cause != "" {
		return action + " · " + cause
	}
	return action + "   s Send now"
}
