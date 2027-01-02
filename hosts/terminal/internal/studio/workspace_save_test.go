package studio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestChatWorkspaceSaveReview(t *testing.T) {
	w := fixture(t)
	scriptedChat(t, w, "unexpected", false)
	w.layout = node{Pane: "chat"}
	w.layout.divide("row", "status")
	w.layout.Ratio = 62
	w.attachment = "private"
	const request = "Save this workspace as Morning Review"
	w.draft.set(request)
	w.submit()
	if w.menu != "Layout name" || w.query.text() != "Morning Review" || w.busy != "" || len(w.history) != 0 {
		t.Fatal("missing local review", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != request || w.attachment != "private" {
		t.Fatal("cancel lost context")
	}
	w.submit()
	keyboard(w, tcell.KeyEnter)
	saved, err := loadSettings(w.config)
	if err != nil || saved.Layouts["Morning Review"].Ratio != 62 || w.name != "Morning Review" || w.draft.text() != "" || w.attachment != "private" {
		t.Fatal("missing saved layout", err, w.notice)
	}
	w.layout.Ratio = 50
	w.draft.set(request)
	w.submit()
	keyboard(w, tcell.KeyEnter)
	if w.confirm == nil {
		t.Fatal("overwrite not reviewed")
	}
	typeText(w, "n")
	if w.draft.text() != request || w.prefs.Layouts["Morning Review"].Ratio != 62 {
		t.Fatal("decline changed state")
	}
	w.submit()
	keyboard(w, tcell.KeyEnter)
	typeText(w, "y")
	if w.draft.text() != "" || w.prefs.Layouts["Morning Review"].Ratio != 50 {
		t.Fatal("failed replace")
	}
}

func TestLayoutSaveFailureKeepsState(t *testing.T) {
	w := fixture(t)
	prior := w.name
	w.config = filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(w.config, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	w.draft.set("/save Engineering")
	w.submit()
	_, present := w.prefs.Layouts["Engineering"]
	if present || w.name != prior || w.draft.text() != "/save Engineering" || !strings.Contains(w.notice, "Cannot save") {
		t.Fatal("failed save changed workspace", w.name, w.notice)
	}
	w.draft.set("/save ../outside")
	w.submit()
	if w.draft.text() == "" {
		t.Fatal("invalid name erased request")
	}
}
