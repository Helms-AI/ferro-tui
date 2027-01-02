package studio

import (
	"os"
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func paneChatFixture(t *testing.T) (*workspace, mod.Entry) {
	t.Helper()
	w, e := editDashboardFixture(t, "chat")
	delete(w.prefs.Panes, "chat")
	scriptedChat(t, w, "unexpected dispatch", false)
	w.attachment = "private context"
	return w, e
}

func assertPaneChatLocal(t *testing.T, w *workspace) {
	t.Helper()
	if w.attachment != "private context" || len(w.history) != 0 || w.busy != "" || len(w.chat.queue) != 0 || w.confirm != nil {
		t.Fatal("pane request escaped local review or lost context", w.notice)
	}
}

func TestPaneChatReview(t *testing.T) {
	w, e := paneChatFixture(t)
	for _, input := range []string{"Use dashboard pulse in Tools", "Use dashboard Private name in Tools"} {
		w.draft.set("")
		typeText(w, input)
		keyboard(w, tcell.KeyEnter)
		assertPaneChatLocal(t, w)
		if rows := w.options(); w.menu != "Bind Tools" || w.choice >= len(rows) || rows[w.choice].label != e.Title || w.prefs.Panes["tools"].active() {
			t.Fatal("missing dashboard review", w.menu, w.notice)
		}
		keyboard(w, tcell.KeyEscape)
		if w.draft.text() != input || w.prefs.Panes["tools"].active() {
			t.Fatal("cancellation lost draft or bound Tools")
		}
	}
	keyboard(w, tcell.KeyEnter)
	keyboard(w, tcell.KeyEnter)
	assertPaneChatLocal(t, w)
	want := paneBinding{Dashboard: e.ID, Path: e.Path}
	saved, err := loadSettings(w.config)
	if err != nil || w.prefs.Panes["tools"] != want || saved.Panes["tools"] != want {
		t.Fatal("dashboard not bound", err, w.notice)
	}
	for w.menu != "" {
		prior := w.menu
		keyboard(w, tcell.KeyEscape)
		if prior == w.menu {
			t.Fatal("cannot leave bindings")
		}
	}
	w.draft.set("")
	typeText(w, "Restore built-in Tools")
	keyboard(w, tcell.KeyEnter)
	assertPaneChatLocal(t, w)
	if w.menu != "Bind Tools" || w.choice != 0 || w.options()[0].label != "Built-in" || w.prefs.Panes["tools"] != want {
		t.Fatal("restore skipped review", w.menu, w.notice)
	}
	keyboard(w, tcell.KeyEnter)
	saved, err = loadSettings(w.config)
	if err != nil || w.prefs.Panes["tools"].active() || saved.Panes["tools"].active() {
		t.Fatal("Tools still bound", err, w.notice)
	}
	assertPaneChatLocal(t, w)
}

func TestPaneChatUnavailable(t *testing.T) {
	for _, scenario := range []string{"missing", "title", "stale", "stale at review", "form"} {
		t.Run(scenario, func(t *testing.T) {
			w, e := paneChatFixture(t)
			input := "Use dashboard pulse in Tools"
			switch scenario {
			case "missing":
				input = "Use dashboard Missing in Tools"
			case "title":
				input = "Use dashboard " + e.Title + " in Tools"
			case "form":
				m := modWizard{name: "Greeting", menu: "Mods"}.manifest()
				if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
					t.Fatal(err)
				}
				entries, err := w.modCatalog().Scan(t.Context(), []string{"codex"}, nil)
				if err != nil || len(entries) != 2 {
					t.Fatal("missing form", err)
				}
				w.receiveMods(modEvent{done: true, entries: entries, providers: w.agents})
				input = "Use dashboard " + m.ID + " in Tools"
			case "stale at review":
				typeText(w, input)
				keyboard(w, tcell.KeyEnter)
				if w.menu != "Bind Tools" {
					t.Fatal("missing review", w.notice)
				}
				fallthrough
			case "stale":
				if err := os.WriteFile(e.Path, []byte(e.Source+"\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if scenario != "stale at review" {
				typeText(w, input)
			}
			keyboard(w, tcell.KeyEnter)
			assertPaneChatLocal(t, w)
			if w.prefs.Panes["tools"].active() || w.draft.text() != input || w.notice == "" || scenario != "stale at review" && w.menu != "" {
				t.Fatal("unavailable dashboard staged or dropped", w.menu, w.notice)
			}
		})
	}
}

func TestPaneChatFollowupLocal(t *testing.T) {
	w := queueTwo(t)
	original := slices.Clone(w.chat.queue)
	keyboard(w, tcell.KeyCtrlY)
	typeText(w, "y")
	finishChat(t, w, false)
	before, turns := w.chat.editing, len(w.history)
	if before == nil {
		t.Fatal("missing follow-up editor")
	}
	for _, input := range []string{"Use dashboard pulse in Tools", "Restore built-in Tools", "Use dashboard Missing in Tools"} {
		w.draft.set(input)
		keyboard(w, tcell.KeyEnter)
		if w.chat.editing != before || w.draft.text() != input || !slices.Equal(w.chat.queue, original[1:]) || w.menu != "" || len(w.history) != turns || w.busy != "" {
			t.Fatal("follow-up dispatched or changed", w.notice)
		}
	}
	keyboard(w, tcell.KeyEscape)
	if !slices.Equal(w.chat.queue, original) {
		t.Fatal("lost queue")
	}
}
