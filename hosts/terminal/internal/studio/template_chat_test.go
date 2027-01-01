package studio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestTemplateTransferChat(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	path := filepath.Join(t.TempDir(), "Team Views.json")
	export := "Export dashboard Quality to " + path
	w.draft.set(export)
	w.submit()
	if w.menu != templateExportField || w.query.text() != path || w.confirm != nil || w.draft.text() != export {
		t.Fatal("expected staged export only", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEscape)
	if w.draft.text() != export {
		t.Fatal("cancel lost request")
	}
	w.submit()
	keyboard(w, tcell.KeyEnter)
	if _, err := os.Stat(path); !os.IsNotExist(err) || w.confirm == nil {
		t.Fatal("missing export review")
	}
	typeText(w, "y")
	open := "Open dashboard templates from " + path
	w.draft.set(open)
	w.submit()
	if w.menu != templateFileField || w.query.text() != path || len(w.mods.pack) != 0 {
		t.Fatal("expected staged path", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != templatePackMenu {
		t.Fatal(w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	if w.menu != builderMenu || w.mods.builder.original != nil || w.mods.builder.preview.entry.Title != e.Title || !e.Current() {
		t.Fatal("not an independent draft", w.notice)
	}
}
func TestUnknownExportPreservesAttachment(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "chat")
	text := "Export dashboard Missing to secret.json"
	w.draft.set(text)
	w.attachment = "staged"
	if !w.modChat(text) || w.menu != "" || w.draft.text() != text || w.attachment != "staged" || w.notice == "" {
		t.Fatal("unknown name leaked or lost draft")
	}
}
