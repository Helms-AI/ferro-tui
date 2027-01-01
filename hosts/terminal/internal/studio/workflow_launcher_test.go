package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestComposeWorkflowLauncher(t *testing.T) {
	for _, mode := range []string{"build", "stale", "cancel", "single", "draft", "busy"} {
		t.Run(mode, func(t *testing.T) {
			w, e := workflowLookupFixture(t)
			w.layout, w.focus = node{Pane: "chat"}, 0
			other := e.Manifest
			other.ID, other.Name = "second", "Release gate"
			if err := w.modCatalog().Create(t.TempDir(), other); err != nil {
				t.Fatal(err)
			}
			entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
			if err != nil {
				t.Fatal(err)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			const req = "Build a workflow dashboard"
			w.draft.set(req)
			w.submit()
			if w.menu != "Choose workflows" || len(w.options()) != 2 || !w.localDashboardRequest(req) {
				t.Fatal("missing picker", w.menu, w.notice)
			}
			typeText(w, "second")
			if mode != "single" {
				keyboard(w, tcell.KeyTab)
				s := composerScreen(t, 40, 14)
				w.paint(s)
				if !strings.Contains(screenText(s), "✓") || !strings.Contains(screenText(s), "Enter Preview") {
					t.Fatal(screenText(s))
				}
				keyboard(w, tcell.KeyCtrlU)
				typeText(w, "brief")
				keyboard(w, tcell.KeyTab)
				keyboard(w, tcell.KeyTab)
				keyboard(w, tcell.KeyTab)
			}
			switch mode {
			case "cancel":
				keyboard(w, tcell.KeyEscape)
				if w.draft.text() != req || w.menu != "" {
					t.Fatal(w.menu, w.draft.text())
				}
				return
			case "stale":
				if err := os.WriteFile(e.Path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			case "draft":
				w.draft.set("new message")
			case "busy":
				w.busy = "active"
			}
			keyboard(w, tcell.KeyEnter)
			if mode == "stale" || mode == "draft" || mode == "busy" {
				if w.menu != "Choose workflows" || w.mods.builder.history.Revision() != 0 || w.draft.text() == "" {
					t.Fatal(w.menu, w.notice)
				}
				return
			}
			b := &w.mods.builder
			want := 2
			if mode == "single" {
				want = 1
			}
			view := b.preview.entry.View
			if w.menu != builderMenu || b.history.Revision() != 1 || len(view) != want || view[0].Value != "workflow:second" || want == 2 && view[1].Value != "workflow:brief" || w.attachment != "private notes" || w.busy != "" || w.confirm != nil || len(w.history) != 0 || w.draft.text() != "" {
				t.Fatal(w.menu, w.notice, view)
			}
		})
	}
}

func TestLauncherSearchUsesWorkflowIdentity(t *testing.T) {
	w, _ := workflowLookupFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Create a workflow launcher")
	w.submit()
	keyboard(w, tcell.KeyTab)
	typeText(w, "✓")
	if len(w.options()) != 0 {
		t.Fatal("selection mark leaked into search")
	}
	keyboard(w, tcell.KeyCtrlU)
	if len(w.options()) != 1 || !strings.HasPrefix(w.options()[0].label, "✓") {
		t.Fatal("mark lost")
	}
}
