package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestModGuideRequest(t *testing.T) {
	w := fixture(t)
	for _, text := range []string{"Show Mod commands", "What can I do with Mods?", "Show me Mod commands", " Please SHOW me Mod commands. ", "/mod help"} {
		if !w.modGuideRequest(text) {
			t.Errorf("missed %q", text)
		}
	}
	for _, text := range []string{"Show Mod commands from this file", "Show me Mod commands and run tests", "What can I do with Mods in Go?", "Show Mod commands\nopen files", "Show me Mod commands for Daily", "/mod help Daily", "/help", "/mod forms", "/mod workflows"} {
		if w.modGuideRequest(text) {
			t.Errorf("claimed %q", text)
		}
	}
}

func TestModGuideShortcutCompletion(t *testing.T) {
	for prefix, want := range map[string]string{"/mod he": "/mod help", "/mod wor": "/mod workflows"} {
		w := newPointerTest(t, "Chat").workspace
		typeText(w, prefix)
		keyboard(w, tcell.KeyTab)
		if strings.TrimSpace(w.draft.text()) != want || w.menu != "" || len(w.history) != 0 {
			t.Errorf("%q failed to stage %q", prefix, want)
		}
	}
}

func TestModGuideShortcutCollision(t *testing.T) {
	for _, key := range []string{"help", "workflows"} {
		for _, field := range []string{"ID", "name"} {
			m := previewExample()
			if field == "ID" {
				m.ID = key
			} else {
				m.Name = strings.ToUpper(key)
			}
			w, _ := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			command := "/mod " + key
			if w.modGuideRequest(command) || w.workflowLibraryRequest(command) {
				t.Errorf("%q claimed registered %s", command, field)
			}
			rows := w.commandChoices(command)
			if len(rows) != 1 || rows[0].label != "/mod "+m.ID || rows[0].detail != "Open "+m.Name {
				t.Errorf("%q shadowed registered %s", command, field)
			}
			if !w.modGuideRequest("Show Mod commands") {
				t.Error("registration blocked conversational guide")
			}
		}
	}
}
