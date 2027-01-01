package studio

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRegisteredDashboardOpenKeyInMods(t *testing.T) {
	w, original := offlineRevisionFixture(t, "chat")
	raw, err := json.Marshal(original.Manifest)
	if err != nil {
		t.Fatal(err)
	}
	raw = bytes.Replace(raw, []byte("{"), []byte(`{"open_key":"3",`), 1)
	if err := os.WriteFile(original.Path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 1 {
		t.Fatal("expected one registered dashboard", err)
	}
	if entries[0].Problem != "" || entries[0].ID != original.ID {
		t.Fatal("dashboard with open_key rejected", entries[0].Problem)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	const draft = "private draft"
	const attachment = "private notes"
	w.draft.set(draft)
	w.attachment = attachment
	keyboard(w, tcell.KeyF9)
	s := composerScreen(t, 120, 40)
	w.paint(s)
	if w.menu != "Mods" || !strings.Contains(screenText(s), "Alt+3") {
		t.Fatal("missing dashboard shortcut in F9", screenText(s))
	}
	typeText(w, "3")
	if w.menu != "Mods" || w.query.text() != "3" || w.active().Pane != "chat" {
		t.Fatal("plain 3 must search the Mods menu", w.menu, w.query.text())
	}
	keyboard(w, tcell.KeyCtrlU)
	w.key(tcell.NewEventKey(tcell.KeyRune, '3', tcell.ModAlt))
	if w.menu != "" || w.active().Pane != "mod" || w.active().Mod != original.ID {
		t.Fatal("Alt+3 did not open the registered dashboard", w.menu, w.notice)
	}
	if w.draft.text() != draft || w.attachment != attachment || w.busy != "" || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || w.parallel.busy() || !entries[0].Current() {
		t.Fatal("shortcut changed private Chat, wrote the dashboard or dispatched work", w.notice)
	}
}
