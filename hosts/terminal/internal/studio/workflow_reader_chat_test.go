package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestWorkflowReaderChat(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	scriptedChat(t, w, "unexpected dispatch", false)
	w.layout, w.focus = node{Pane: "chat"}, 0
	prompt := "Review design\nCheck risks\n" + strings.Repeat("Inspect the changes\n", 18) + "Final passage"
	w.history = []turn{
		{who: "You", body: prompt}, {who: "Codex", body: "private reply"},
		{who: "You", body: "Skip this"}, {who: "Codex", body: "private reply"},
		{who: "You", body: "Summarize"}, {who: "Codex", body: "private reply"},
	}
	w.draft.set(reuseConversation)
	w.submit()
	s := composerScreen(t, 40, 14)
	paint := func() string {
		t.Helper()
		w.paint(s)
		text := screenText(s)
		if strings.Contains(text, "private reply") || w.busy != "" || w.chat.ctx != nil || len(w.history) != 6 || w.mods.builder.request.Prompt != "" || w.mods.builder.replies != nil {
			t.Fatal("workflow picker exposed a reply or dispatched a request")
		}
		return text
	}
	paint()
	typeText(w, " ")
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyDown)
	keyboard(w, tcell.KeyRight)
	first := paint()
	if !strings.Contains(first, "Your prompt") || !strings.Contains(first, "Review design") || !strings.Contains(first, "Check risks") || strings.Contains(first, "Final passage") {
		t.Fatal("Right should open the beginning of the selected prompt", first)
	}
	keyboard(w, tcell.KeyEnd)
	if last := paint(); !strings.Contains(last, "Final passage") || strings.Contains(last, "Review design") {
		t.Fatal("End missed final passage", last)
	}
	typeText(w, " ")
	if text := paint(); !strings.Contains(text, "Your prompt") {
		t.Fatal("marking exited reader", text)
	}
	keyboard(w, tcell.KeyEscape)
	text := paint()
	if w.menu != workflowMenu || w.choice != 2 || w.draft.text() != reuseConversation || !strings.Contains(text, "[x] Summarize") || !strings.Contains(text, "[x] Review") || !strings.Contains(text, "[ ] Skip this") {
		t.Fatal("lost picker marks, focus or draft", text)
	}
	keyboard(w, tcell.KeyEnter)
	paint()
	if w.menu != builderMenu || !strings.HasPrefix(w.mods.builder.preview.entry.Template, "1. "+prompt+"\n\n2. Summarize\n\nTarget:") {
		t.Fatal("expected both original prompts in chronological order", w.menu, w.notice)
	}
}
