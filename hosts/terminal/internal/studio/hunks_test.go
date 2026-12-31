package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

const initialText = "namespace demo;\n// untouched\nold\n"
const proposedText = "```diff\n--- a/main.ferro\n+++ b/main.ferro\n@@ -1 +1,2 @@\n+// extra\n namespace demo;\n@@ -3 +4 @@\n-old\n+new\n```"

func hunkFixture(t *testing.T, mode string) (*workspace, string) {
	t.Helper()
	w := fixture(t)
	w.prefs.Mode = mode
	path := filepath.Join(w.dir, "main.ferro")
	if err := os.WriteFile(path, []byte(initialText), 0600); err != nil {
		t.Fatal(err)
	}
	w.answer(proposedText)
	return w, path
}

func checkFile(t *testing.T, path, text string) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || string(b) != text {
		t.Fatalf("expected %q got %q: %v", text, b, err)
	}
}

func TestHunksReviewSelectedPreviewAndUndo(t *testing.T) {
	w, path := hunkFixture(t, "Review")
	s := composerScreen(t, 40, 14)
	keyboard(w, tcell.KeyF6)
	w.paint(s)
	shown := screenText(s)
	if !strings.Contains(shown, "Hunk 1/2") || !strings.Contains(shown, "+// extra") || strings.Contains(shown, "+new") {
		t.Errorf("expected only first hunk\n%s", shown)
	}
	typeText(w, " ")
	keyboard(w, tcell.KeyRight)
	w.paint(s)
	if !strings.Contains(screenText(s), "Hunk 2/2") || !strings.Contains(screenText(s), "+new") {
		t.Errorf("wrong hunk\n%s", screenText(s))
	}
	typeText(w, "p")
	w.paint(s)
	shown = screenText(s)
	if !strings.Contains(shown, "// untouched") || !strings.Contains(shown, "new") || strings.Contains(shown, "extra") || strings.Contains(shown, "@@") {
		t.Errorf("preview must be the exact selected result\n%s", shown)
	}
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil || !strings.Contains(w.question, "1 of 2") || !strings.Contains(w.question, "main.ferro") {
		t.Errorf("approval scope: %q", w.question)
	}
	checkFile(t, path, initialText)
	typeText(w, "y")
	selected := strings.ReplaceAll(initialText, "old", "new")
	checkFile(t, path, selected)
	if w.source != selected {
		t.Error("stale source after selective apply")
	}
	keyboard(w, tcell.KeyCtrlP)
	typeText(w, "undo last source edit")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("undo must ask first")
	}
	checkFile(t, path, selected)
	typeText(w, "y")
	checkFile(t, path, initialText)
	if w.source != initialText {
		t.Error("stale source after undo")
	}
}

func TestHunksExcludeAllAndDiscard(t *testing.T) {
	w, path := hunkFixture(t, "Review")
	keyboard(w, tcell.KeyF6)
	typeText(w, " ")
	keyboard(w, tcell.KeyRight)
	typeText(w, " ")
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil {
		t.Error("empty selection can apply")
	}
	typeText(w, "d")
	checkFile(t, path, initialText)
	if w.proposal.kind != "" {
		t.Error("discard kept pending edit")
	}
}

func TestHunksApplyAfterUserEdit(t *testing.T) {
	w, path := hunkFixture(t, "Review")
	keyboard(w, tcell.KeyF6)
	keyboard(w, tcell.KeyEnter)
	changed := strings.ReplaceAll(initialText, "untouched", "hand-edited")
	if err := os.WriteFile(path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	checkFile(t, path, changed)
	if !strings.Contains(w.notice, "changed") {
		t.Error("missing stale message", w.notice)
	}
}

func TestHunksAutoEditAndUndoGuards(t *testing.T) {
	w, path := hunkFixture(t, "Auto edit")
	after := "// extra\n" + strings.ReplaceAll(initialText, "old", "new")
	checkFile(t, path, after)
	w.prefs.Mode = "Read only"
	typeText(w, "/undo")
	keyboard(w, tcell.KeyEnter)
	if w.confirm != nil {
		t.Fatal("read-only allowed undo")
	}
	w.prefs.Mode = "Review"
	typeText(w, "/undo")
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("no undo after auto edit")
	}
	changed := after + "// subsequent change\n"
	if err := os.WriteFile(path, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	typeText(w, "y")
	checkFile(t, path, changed)
	if !strings.Contains(w.notice, "changed") {
		t.Error("missing stale undo message", w.notice)
	}
}

func TestHunksSingleChangeControls(t *testing.T) {
	w, path := hunkFixture(t, "Review")
	keyboard(w, tcell.KeyF6)
	typeText(w, "d")
	w.answer("```diff\n--- a/main.ferro\n+++ b/main.ferro\n@@ -3 +3 @@\n-old\n+new\n```")
	keyboard(w, tcell.KeyF6)
	if hint := w.footer(40); strings.Contains(hint, "←") || !strings.Contains(hint, "Preview") || width(hint) > 38 {
		t.Errorf("single hunk footer offers unavailable navigation: %q", hint)
	}
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.question, "one hunk") {
		t.Errorf("expected singular scoped question: %q", w.question)
	}
	typeText(w, "n")
	checkFile(t, path, initialText)
}
