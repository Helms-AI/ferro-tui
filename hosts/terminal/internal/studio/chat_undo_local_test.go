package studio

import "testing"

func TestChatMoveUndoStaysLocal(t *testing.T) {
	w := fixture(t)
	request := "Undo the last Chat move"
	if !w.localDashboardRequest(request) {
		t.Fatal("undo would be sent to provider in a follow-up")
	}
	w.draft.set(request)
	w.submit()
	if w.notice != "No Chat move to undo" || w.draft.text() != request {
		t.Fatal("expected local explanation without consuming draft", w.notice)
	}
}
