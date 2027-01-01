package studio

import (
	"strconv"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

func TestInstalledFormLocalPreviewCues(t *testing.T) {
	for _, cols := range []int{40, 72, 108} {
		t.Run(strconv.Itoa(cols), func(t *testing.T) {
			m := modWizard{name: "Greeting", menu: "Utilities"}.manifest()
			w, saved := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries, providers: []agent.Provider{{ID: "codex", Name: "Codex"}}})
			w.prefs.Agent = "codex"
			w.layout, w.focus = node{Pane: "mod", Mod: saved.ID}, 0
			w.draft.set("unsent")
			w.attachment = "private notes"
			screen := composerScreen(t, cols, 16)
			paint := func() string {
				t.Helper()
				w.paint(screen)
				rows := strings.Split(screenText(screen), "\n")
				footer := rows[len(rows)-1]
				if !strings.Contains(footer, "Enter Preview") || strings.Contains(footer, "Enter Run") {
					t.Errorf("misleading form footer %q", footer)
				}
				return strings.Join(rows[:len(rows)-1], "\n")
			}
			body := paint()
			if !strings.Contains(body, "Local preview") || strings.Contains(body, "Codex ·") || strings.Contains(body, "Enter to run") {
				t.Errorf("expected local form guidance, got\n%s", body)
			}
			typeText(w, "Ada")
			keyboard(w, tcell.KeyEnter)
			if body := paint(); !strings.Contains(body, "Hello, Ada!") {
				t.Error("missing rendered result", body)
			}
			if w.menu != "" || w.active().Mod != saved.ID || w.busy != "" || w.confirm != nil || w.chat.ctx != nil || w.parallel.busy() || len(w.runs.latest) != 0 || len(w.history) != 0 || w.draft.text() != "unsent" || w.attachment != "private notes" || !saved.Current() {
				t.Fatal("preview dispatched work or changed Chat or the installed form", w.notice)
			}
		})
	}
}
