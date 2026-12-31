package studio

import (
	"context"
	"errors"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

type chatRecovery struct {
	contextBudget    historyBudget
	savedNames       []string
	files            map[string]sourceStamp
	receipts         []*modReceipt
	recall           promptRecall
	queue            []followUp
	requeueAt        int // One-based position of a follow-up being edited during a reply.
	held             bool
	offered          map[string]modOffer
	action           *chatModReview
	local            localContext
	handoff          contextItem
	target           *runner.Diagnostic
	staged           bool
	requireReview    bool
	attached         *runner.Diagnostic
	ctx              context.Context
	inFlight, failed *chatAttempt
	deferred         *chatProposal
}

type chatAttempt struct {
	files  []chatFile
	local  localContext
	target *runner.Diagnostic
	item   contextItem
	staged bool
	draft  string
}

// A newly staged attachment takes precedence over a prior handoff. Only
// successful exchanges enter the conversation, just like the transcript.
func (w *workspace) nextChatAttempt() chatAttempt {
	if w.attachment != "" {
		item := contextItem{label: w.attachmentName, body: w.attachment}
		return chatAttempt{local: w.chat.local, target: w.chat.attached, item: item, staged: w.chat.staged}
	}
	return chatAttempt{target: w.chat.target, item: w.chat.handoff, staged: w.chat.handoff.body != ""}
}

func (c *chatRecovery) rememberContext() {
	if c.inFlight == nil {
		return
	}
	c.target = c.inFlight.target
	c.handoff = contextItem{}
	if c.inFlight.staged {
		c.handoff = c.inFlight.item
		// Earlier advice remains in history even after detaching the snapshot.
		c.requireReview = true
	}
}

// Keep interrupted exchanges on screen. Neither half belongs in a future
// provider prompt, even if the visible reply includes a complete code fence.
func (w *workspace) finishChat(err error) {
	answer := w.live.String()
	w.live.Reset()
	w.chat.ctx = nil
	w.chat.failed = nil
	interrupted := err != nil
	if interrupted && len(w.history) > 0 {
		w.history[len(w.history)-1].incomplete = true
	}
	report := closedReport(w.details, w.started, false, false, interrupted, err)
	w.history = append(w.history, turn{who: w.provider().Name, body: answer, incomplete: interrupted, report: report})
	if interrupted {
		w.chat.failed = w.chat.inFlight
		w.notice = err.Error()
		if errors.Is(err, context.Canceled) {
			w.notice = "Canceled"
		}
	} else {
		w.chat.rememberContext()
		w.answer(answer)
	}
	w.chat.inFlight = nil
	w.advanceQueue(!interrupted)
}

func (w *workspace) chatRetryAvailable() bool {
	return w.chat.failed != nil && w.busy == "" && w.confirm == nil
}

func (w *workspace) retryChat() {
	if !w.chatRetryAvailable() {
		return
	}
	request := w.chat.failed
	restore := func() {
		w.show("chat")
		w.draft.set(request.draft)
		w.rememberFiles(request.files)
		w.chat.local = request.local
		w.chat.attached = request.target
		w.chat.staged = request.staged
		w.attachmentName, w.attachment = request.item.label, request.item.body
		w.chat.failed = nil
		w.notice = "Draft restored · Enter to send"
	}
	draft := w.draft.text()
	newDraft := draft != "" && draft != request.draft
	newAttachment := w.attachment != "" && w.nextChatAttempt().item != request.item
	if newDraft || newAttachment {
		w.ask("Replace the current Chat draft and attachment with the interrupted request?", restore)
		return
	}
	restore()
}
