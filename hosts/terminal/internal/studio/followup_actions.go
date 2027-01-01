package studio

import (
	"fmt"
	"slices"
	"strings"
)

type queueSelection struct {
	index int
	item  followUp
}

func (s queueSelection) matches(queue []followUp) bool {
	return s.index >= 0 && s.index < len(queue) && queue[s.index] == s.item
}

// Keep the selected message in the queue until both the approval and
// cancellation are resolved. Queued events can finish the old request
// while the user is reading the confirmation.
func (w *workspace) sendSelected(index int) {
	c := &w.chat
	if index < 0 || index >= len(c.queue) || c.priority != nil {
		return
	}
	choice := queueSelection{index, c.queue[index]}
	if why := w.queueBlock(choice.item); why != "" {
		w.notice = "Cannot send · " + why
		return
	}
	active := c.ctx
	prompt := "Send this follow-up now?"
	if active != nil {
		prompt = "Stop the current reply and send this follow-up now?"
	}
	if len(c.queue) > 1 {
		prompt += " Other follow-ups will stay paused."
	}
	prompt += fmt.Sprintf("\n\nTo %s\n%s", choice.item.provider.Name, choice.item.text)
	w.ask(prompt, func() {
		if !choice.matches(c.queue) || active != c.ctx || c.priority != nil {
			w.notice = "Conversation changed · Review again"
			return
		}
		if why := w.queueBlock(choice.item); why != "" {
			c.holdQueue(why)
			w.notice = "Cannot send · " + why
			return
		}
		w.menuAt("")
		if active == nil {
			c.holdQueue("sent correction")
			w.dispatchFollowup(index)
			return
		}
		c.priority = &choice
		w.cancel()
	})
}

type followupEdit struct {
	queueSelection
	previous editor
	files    map[string]sourceStamp
}

func (w *workspace) editFollowup(i int) {
	c := &w.chat
	if i < 0 || i >= len(c.queue) || c.priority != nil {
		return
	}
	if c.editing != nil {
		w.notice = "Finish editing · Esc to restore"
		return
	}
	choice := queueSelection{i, c.queue[i]}
	edit := func() {
		if !choice.matches(c.queue) {
			w.notice = "Queue changed · Review again"
			return
		}
		c.editing = &followupEdit{choice, w.draft, c.files}
		c.files = nil
		w.draft.set(choice.item.text)
		c.queue = slices.Delete(c.queue, i, i+1)
		w.menuAt("")
		w.show("chat")
		w.notice = "Editing follow-up · Esc to restore"
	}
	if w.draft.text() != "" {
		w.ask("Edit this follow-up? Your current draft will be set aside until you finish.", edit)
		return
	}
	edit()
}

func (w *workspace) endFollowupEdit() {
	c := &w.chat
	e := c.editing
	w.draft, c.files, c.editing = e.previous, e.files, nil
	if len(c.queue) == 0 {
		c.releaseQueue()
	} else if c.cause == "editing follow-up" {
		c.holdQueue("reply finished")
	}
}

func (w *workspace) cancelFollowupAction() bool {
	c := &w.chat
	switch {
	case c.priority != nil:
		c.priority = nil
		c.holdQueue("send canceled")
		w.notice = "Send canceled · Follow-up kept"
	case c.editing != nil:
		e := c.editing
		c.queue = slices.Insert(c.queue, e.index, e.item)
		w.endFollowupEdit()
		w.notice = "Queue and draft restored"
	default:
		return false
	}
	return true
}

func (w *workspace) submitFollowupEdit() {
	c := &w.chat
	e := c.editing
	text := w.draft.text()
	if strings.TrimSpace(text) == "" {
		w.notice = "Enter a message · Esc to restore"
		return
	}
	if strings.HasPrefix(strings.TrimSpace(text), "/") || hasFileRefs(text) || w.attachment != "" {
		w.notice = "Follow-ups require plain text · Esc to restore"
		return
	}
	// Edited follow-ups bypass Chat's local routing both while queued and
	// when the active reply has already finished.
	if w.localDashboardRequest(text) {
		w.notice = "Use Chat · Esc to restore queue"
		return
	}
	if c.ctx != nil {
		if c.ctx.Err() != nil {
			w.notice = "Wait for the reply to stop"
			return
		}
		q := e.item
		q.text = text
		c.queue = slices.Insert(c.queue, e.index, q)
		w.endFollowupEdit()
		w.notice = "Follow-up updated"
		return
	}
	if w.busy != "" || w.provider().ID == "" {
		w.notice = "Wait for Chat to be available"
		return
	}
	if reason := w.followupChange(e.item); reason != "" {
		w.notice = reason + " · Esc to restore"
		return
	}
	w.send(text)
	if c.inFlight != nil {
		w.endFollowupEdit()
	}
}
