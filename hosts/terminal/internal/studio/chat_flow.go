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

func (w *workspace) queueOptions() []option {
	var rows []option
	for i, q := range w.chat.queue {
		rows = append(rows, option{fmt.Sprintf("%d   %s", i+1, strings.Join(strings.Fields(q.text), " ")), "", func() { w.editFollowup(i) }})
	}
	return rows
}

func (w *workspace) queueKey(k *tcell.EventKey) bool {
	key := k.Key()
	queue := w.chat.queue
	i := w.choice
	if i < 0 || i >= len(queue) || !w.canManageQueue() {
		return false
	}
	if key == tcell.KeyRune && k.Modifiers() == tcell.ModNone {
		switch k.Rune() {
		case 'p':
			if w.chat.held {
				w.resumeQueue()
			} else {
				w.pauseQueue()
			}
			return true
		case 's':
			w.sendSelected(i)
			return true
		}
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
				w.chat.releaseQueue()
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
	if len(w.chat.queue) > 0 || w.chat.editing != nil {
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
		w.queueCommand(arg)

	default:
		return false
	}
	return true
}
