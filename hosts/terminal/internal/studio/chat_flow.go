package studio

import (
	"fmt"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
	"slices"
	"strings"
)

const (
	promptMenu = "Prompt history"
	queueMenu  = "Follow-ups"
)

type promptRecall struct {
	picked   bool
	entries  []string
	original editor
	index    int
}

func (w *workspace) priorPrompts() []string {
	var prompts []string
	for _, t := range slices.Backward(w.history) {
		if t.who == "You" && t.body != "" && !slices.Contains(prompts, t.body) {
			prompts = append(prompts, t.body)
		}
	}
	return prompts
}

func (w *workspace) recallPrompt(delta int) bool {
	r := &w.chat.recall
	if r.picked {
		// Picker results keep normal vertical motion. Down past the last
		// row returns to the draft, including its cursor and edit history.
		layout := w.draft.layout(w.draft.columns)
		if delta < 0 || layout.caret+delta < len(layout.rows) {
			return false
		}
	}
	if len(r.entries) == 0 {
		if delta > 0 || w.draft.layout(w.draft.columns).caret != 0 {
			return false
		}
		*r = promptRecall{entries: w.priorPrompts(), original: w.draft, index: -1}
		if len(r.entries) == 0 {
			return false
		}
	}
	r.index = min(len(r.entries)-1, r.index-delta)
	if r.index < 0 {
		w.draft = r.original
		*r = promptRecall{}
	} else {
		w.draft.set(r.entries[r.index])
	}
	return true
}

func (w *workspace) promptOptions() []option {
	var rows []option
	for _, prompt := range w.priorPrompts() {
		label := strings.Join(strings.Fields(prompt), " ")
		rows = append(rows, option{label, "", func() {
			w.menuAt("")
			if w.draft.text() != "" {
				w.chat.recall = promptRecall{entries: []string{prompt}, original: w.draft, picked: true}
			}
			w.draft.set(prompt)
			w.show("chat")
			w.notice = "Prompt restored · Enter to send"
		}})
	}
	return rows
}

// Only a plain follow-up can continue automatically in the same conversation.
type followUp struct {
	text                string
	provider            agent.Provider
	model, mode, effort string
}

func (w *workspace) queueFollowup(text string) {
	if w.chat.inFlight == nil || w.chat.ctx == nil {
		w.notice = "Finish the active task first"
		return
	}
	if w.attachment != "" || strings.HasPrefix(strings.TrimSpace(w.draft.text()), "/") || hasFileRefs(text) {
		w.notice = "Send commands and file context after this reply"
		return
	}
	if len(w.chat.queue) >= 8 {
		w.notice = "Queue full · /queue to edit"
		return
	}
	p := w.provider()
	at := len(w.chat.queue)
	if w.chat.requeueAt > 0 {
		at = min(at, w.chat.requeueAt-1)
		w.chat.requeueAt = 0
	}
	w.chat.queue = slices.Insert(w.chat.queue, at, followUp{text, p, w.prefs.Models[p.ID], w.prefs.Mode, w.prefs.requestEffort(p.ID)})
	w.draft.set("")
	w.notice = "Queued · Ctrl+Y to edit"
}

func (w *workspace) advanceQueue(ok bool) {
	c := &w.chat
	// If the reply arrived before the edit was submitted, even an emptied
	// composer is not permission to skip the edited turn and send the next.
	if c.requeueAt > 0 {
		c.requeueAt = 0
		c.held = len(c.queue) > 0
		return
	}
	if len(c.queue) == 0 {
		return
	}
	q := c.queue[0]
	if !ok || c.held || w.confirm != nil || w.proposal.kind != "" || c.deferred != nil || w.menu != "" || w.attachment != "" || w.draft.text() != "" || w.pasting || w.busy != "" || q.provider != w.provider() || q.model != w.prefs.Models[q.provider.ID] || q.mode != w.prefs.Mode || q.effort != w.prefs.requestEffort(q.provider.ID) {
		c.held = true
		return
	}
	c.queue = slices.Delete(c.queue, 0, 1)
	w.draft.set(q.text)
	w.send(q.text)
}

func (w *workspace) queuedHint() string {
	if len(w.chat.queue) == 0 {
		return ""
	}
	label := "Queued"
	if w.chat.held {
		label = "Paused"
	}
	return fmt.Sprintf("%s %d · /queue · %s", label, len(w.chat.queue), strings.Join(strings.Fields(w.chat.queue[0].text), " "))
}

func (w *workspace) editFollowup(i int) {
	if i < 0 || i >= len(w.chat.queue) {
		return
	}
	edit := func() {
		w.draft.set(w.chat.queue[i].text)
		w.chat.queue = slices.Delete(w.chat.queue, i, i+1)
		if len(w.chat.queue) == 0 {
			w.chat.held = false
		}
		w.menuAt("")
		w.show("chat")
		w.notice = "Follow-up restored · Enter to send"
		if w.chat.inFlight != nil {
			w.chat.requeueAt = i + 1
			w.notice = "Editing follow-up · Enter to queue"
		}
	}
	if w.draft.text() != "" {
		w.ask("Replace the current Chat draft with this follow-up?", edit)
		return
	}
	edit()
}

func (w *workspace) queueOptions() []option {
	var rows []option
	for i, q := range w.chat.queue {
		rows = append(rows, option{fmt.Sprintf("%d   %s", i+1, strings.Join(strings.Fields(q.text), " ")), "", func() { w.editFollowup(i) }})
	}
	return rows
}

func (w *workspace) queueKey(key tcell.Key) bool {
	queue := w.chat.queue
	i := w.choice
	if i >= len(queue) {
		return false
	}
	switch key {
	case tcell.KeyLeft, tcell.KeyRight:
		to := i - 1
		if key == tcell.KeyRight {
			to = i + 1
		}
		if to >= 0 && to < len(queue) {
			queue[i], queue[to] = queue[to], queue[i]
			w.choice = to
		}
	case tcell.KeyCtrlD:
		w.ask("Remove this queued follow-up?", func() {
			w.chat.queue = slices.Delete(queue, i, i+1)
			if len(w.chat.queue) == 0 {
				w.chat.held = false
				w.menuAt("")
			} else {
				w.choice = min(i, len(w.chat.queue)-1)
			}
		})
	default:
		return false
	}
	return true
}

func (w *workspace) newChat() {
	// An explicit /new still discards an untouched patch immediately.
	h := w.edits.pending
	untouched := w.proposal.kind == "diff" && h != nil && h.review.Count() == h.review.Len()
	if w.busy != "" || untouched && w.attachment == "" && len(w.chat.queue) == 0 {
		w.clear()
		return
	}
	w.guardChat("Start over", w.clear)
}

func (w *workspace) guardChat(action string, proceed func()) {
	var lost []string
	if w.draft.text() != "" {
		lost = append(lost, "unsent Chat draft")
	}
	if w.proposal.kind != "" {
		lost = append(lost, "pending review")
	}
	if w.attachment != "" {
		lost = append(lost, "staged context")
	}
	if len(w.chat.queue) > 0 {
		lost = append(lost, "queued follow-ups")
	}
	if action == "Quit" {
		if w.chat.failed != nil {
			lost = append(lost, "interrupted prompt")
		}
		for _, s := range w.parallel.threads {
			if s.draft.text() != "" || s.failed != nil {
				lost = append(lost, "agent drafts")
				break
			}
		}
	}
	if len(lost) > 0 {
		w.ask(action+" and discard "+strings.Join(lost, ", ")+"?", proceed)
		return
	}
	proceed()
}

func (w *workspace) chatCommand(name, arg string) bool {
	switch name {
	case "open":
		if w.openReferences("", arg) {
			w.draft.set("")
		}
	case "find", "prev", "next":
		if w.navigateChat(name, arg) {
			w.draft.set("")
		}
	case "copy":
		if w.copyAnswer("", arg) {
			w.draft.set("")
		}
	case "details":
		w.draft.set("")
		w.providerDetails(arg)
	case "save-chat":
		w.draft.set("")
		w.saveConversation(arg)
	case "resume":
		w.draft.set("")
		w.resumeConversation(arg)
	case "history":
		w.draft.set("")
		w.menuAt(promptMenu)
	case "queue":
		w.draft.set("")
		switch len(w.chat.queue) {
		case 0:
			w.notice = "No queued follow-ups"
		case 1:
			w.editFollowup(0)
		default:
			w.menuAt(queueMenu)
		}
	default:
		return false
	}
	return true
}
