package studio

import (
	"context"
	"errors"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

type chatRecovery struct {
	attached         *runner.Diagnostic
	ctx              context.Context
	inFlight, failed *chatAttempt
	deferred         *chatProposal
}

type chatAttempt struct {
	target                            *runner.Diagnostic
	draft, attachmentName, attachment string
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
	w.history = append(w.history, turn{who: w.provider().Name, body: answer, incomplete: interrupted})
	if interrupted {
		w.chat.failed = w.chat.inFlight
		w.notice = err.Error()
		if errors.Is(err, context.Canceled) {
			w.notice = "Canceled"
		}
	} else {
		w.answer(answer)
	}
	w.chat.inFlight = nil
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
		w.chat.attached = request.target
		w.attachmentName, w.attachment = request.attachmentName, request.attachment
		w.chat.failed = nil
		w.notice = "Draft restored · Enter to send"
	}
	draft := w.draft.text()
	newDraft := draft != "" && draft != request.draft
	newAttachment := w.attachment != "" && (w.attachment != request.attachment || w.attachmentName != request.attachmentName)
	if newDraft || newAttachment {
		w.ask("Replace the current Chat draft and attachment with the interrupted request?", restore)
		return
	}
	restore()
}
