package studio

import (
	"os"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestRejectedPaneChoiceRequiresReopen(t *testing.T) {
	for _, action := range []string{"retry", "reopen", "built-in"} {
		t.Run(action, func(t *testing.T) {
			w, e := editDashboardFixture(t, "tools")
			disabled := paneBinding{Disabled: true}
			w.prefs.Panes["tools"] = disabled
			if err := w.prefs.save(w.config); err != nil {
				t.Fatal(err)
			}
			w.menuAt("Pane bindings")
			manageOption(t, w, "Tools")
			if err := os.WriteFile(e.Path, []byte(e.Source+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			manageOption(t, w, e.Title)
			if rows := w.options(); w.menu != "Bind Tools" || w.choice >= len(rows) || rows[w.choice].detail != "Changed · Reopen" || w.prefs.Panes["tools"] != disabled {
				t.Fatal("stale choice not rejected", w.menu, w.notice)
			}
			if err := os.WriteFile(e.Path, []byte(e.Source), 0600); err != nil {
				t.Fatal(err)
			}
			if !e.Current() {
				t.Fatal("original manifest not restored")
			}
			w.notice = ""
			want := disabled
			menu := "Pane bindings"
			switch action {
			case "retry":
				menu = "Bind Tools"
				keyboard(w, tcell.KeyEnter)
			case "reopen":
				keyboard(w, tcell.KeyEscape)
				w.menuAt("Pane bindings")
				manageOption(t, w, "Tools")
				manageOption(t, w, e.Title)
				want = paneBinding{Dashboard: e.ID, Path: e.Path}
			case "built-in":
				keyboard(w, tcell.KeyUp)
				keyboard(w, tcell.KeyUp)
				keyboard(w, tcell.KeyEnter)
				want = paneBinding{}
			}
			saved, err := loadSettings(w.config)
			if err != nil || w.menu != menu || w.prefs.Panes["tools"] != want || saved.Panes["tools"] != want {
				t.Fatalf("%s expected %q with %+v, got %q with %+v (disk %+v, %v)", action, menu, want, w.menu, w.prefs.Panes["tools"], saved.Panes["tools"], err)
			}
		})
	}
}
