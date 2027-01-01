package studio

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestToolsPickerRejectsStaleDashboard(t *testing.T) {
	for _, change := range []string{"disk", "digest", "duplicate ID", "duplicate path", "removed", "provider", "CLI"} {
		t.Run(change, func(t *testing.T) {
			w, e := editDashboardFixture(t, "tools")
			disabled := paneBinding{Disabled: true}
			w.prefs.Panes["tools"] = disabled
			if err := w.prefs.save(w.config); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(w.config, "settings.json")
			before, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			w.menuAt("Pane bindings")
			manageOption(t, w, "Tools")
			keyboard(w, tcell.KeyDown)
			keyboard(w, tcell.KeyDown)
			if rows := w.options(); w.menu != "Bind Tools" || w.choice >= len(rows) || rows[w.choice].label != e.Title {
				t.Fatal("dashboard not highlighted")
			}
			refresh := func(entries ...mod.Entry) {
				w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
			}
			switch change {
			case "disk", "digest":
				if err := os.WriteFile(e.Path, []byte(e.Source+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
				if change == "digest" {
					entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
					if err != nil || len(entries) != 1 || entries[0].Digest == e.Digest || !entries[0].Current() {
						t.Fatal("missing new valid revision", err)
					}
					refresh(entries...)
				}
			case "duplicate ID":
				other := e
				other.Path = filepath.Join(t.TempDir(), "mod.json")
				refresh(e, other)
			case "duplicate path":
				other := e
				other.ID = "another"
				refresh(e, other)
			case "removed":
				refresh()
			case "provider":
				w.prefs.Agent = "offline"
			case "CLI":
				w.mods.entries[0].CLI = true
			}
			if rows := w.options(); w.choice >= len(rows) || rows[w.choice].label != e.Title {
				t.Fatal("catalog change displaced the highlighted choice")
			}
			w.notice = ""
			keyboard(w, tcell.KeyEnter)
			after, err := os.ReadFile(file)
			if err != nil || !bytes.Equal(before, after) || w.prefs.Panes["tools"] != disabled || w.menu != "Bind Tools" || w.notice == "" {
				t.Fatal("stale choice changed settings or lacked feedback", w.menu, w.notice, err)
			}
			w.notice = "Reloaded"
			if w.options()[w.choice].detail != "Changed · Reopen" {
				t.Fatal("reload notice erased the recovery hint")
			}
			keyboard(w, tcell.KeyUp)
			keyboard(w, tcell.KeyUp)
			keyboard(w, tcell.KeyEnter)
			prefs, err := loadSettings(w.config)
			if err != nil || w.menu != "Pane bindings" || w.prefs.Panes["tools"].active() || prefs.Panes["tools"].active() {
				t.Fatal("Built-in recovery failed", w.menu, w.notice, err)
			}
		})
	}
}
