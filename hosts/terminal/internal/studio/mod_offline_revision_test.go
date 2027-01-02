package studio

import (
	"context"
	"os"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func offlineRevisionFixture(t *testing.T, pane string) (*workspace, mod.Entry) {
	t.Helper()
	m, err := mod.Dashboard("Build status", []mod.Component{{Kind: "button", Action: "build"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name, m.Menu = "quality", "Quality", "Team"
	w, e := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	t.Cleanup(w.mods.builder.stop)
	w.agents = nil
	w.prefs.Agent = "offline"
	w.layout, w.focus = node{Pane: pane}, 0
	switch pane {
	case "mod":
		w.layout.Mod = e.ID
	case "tools":
		w.prefs.Panes = map[string]paneBinding{"tools": {Dashboard: e.ID, Path: e.Path}}
	}
	var calls atomic.Int32
	w.parallel.stream = func(context.Context, agent.Request, func(string)) error { calls.Add(1); return nil }
	t.Cleanup(func() {
		if calls.Load() != 0 {
			t.Error("offline edit contacted an agent")
		}
	})
	return w, e
}

func TestOfflineDashboardRevision(t *testing.T) {
	for _, pane := range []string{"mod", "tools", "chat"} {
		t.Run(pane, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, pane)
			if err := w.modCatalog().SetChatEnabled(e.Path, e.Digest, true); err != nil {
				t.Fatal(err)
			}
			w.paint(composerScreen(t, 40, 14))
			leaf := w.active()
			if pane == "chat" {
				w.draft.set("/mod edit quality")
				w.submit()
			} else {
				w.draft.set("preserve me")
				typeText(w, "/")
			}
			b := &w.mods.builder
			if w.menu != builderMenu || b.original == nil || b.original.Path != e.Path || b.history.Revision() != 1 || b.focus {
				t.Fatal("offline revision unavailable", w.menu, w.notice)
			}
			typeText(w, "Redesign everything")
			keyboard(w, tcell.KeyEnter)
			if b.stage != builderChat || b.instruction.text() != "Redesign everything" || b.request.Prompt != "" || b.replies != nil || w.notice == "" {
				t.Fatal("unsupported edit did not stay local", w.notice)
			}
			keyboard(w, tcell.KeyCtrlU)
			typeText(w, "Add the last test result")
			keyboard(w, tcell.KeyEnter)
			if b.history.Revision() != 2 || len(b.preview.entry.View) != 2 || b.preview.entry.View[1].Binding != "run.test" || b.request.Prompt != "" || b.replies != nil {
				t.Fatal("local edit failed", w.notice)
			}
			keyboard(w, tcell.KeyCtrlS)
			if w.confirm == nil || !strings.Contains(w.question, "run.test") || string(mustRead(t, e.Path)) != e.Source {
				t.Fatal("missing review or premature write")
			}
			typeText(w, "n")
			if w.menu != builderMenu || b.history.Revision() != 2 || string(mustRead(t, e.Path)) != e.Source {
				t.Fatal("cancel lost draft or wrote file")
			}
			keyboard(w, tcell.KeyCtrlS)
			typeText(w, "y")
			finishRevisionScan(t, w)
			next := w.modNamed(e.ID)
			if next == nil || next.Path != e.Path || next.Digest == e.Digest || next.ChatEnabled || !next.CanRestore || len(next.View) != 2 || next.View[1].Binding != "run.test" || next.Menu != e.Menu || w.busy != "" || w.confirm != nil || len(w.runs.latest) != 0 {
				t.Fatal("save failed or granted permission", w.notice)
			}
			if pane != "chat" && (w.active() != leaf || w.draft.text() != "preserve me") {
				t.Fatal("changed originating pane or unsent draft")
			}
		})
	}
}

func TestOfflineDashboardRevisionFreshness(t *testing.T) {
	for _, phase := range []string{"open", "approve"} {
		t.Run(phase, func(t *testing.T) {
			w, e := offlineRevisionFixture(t, "tools")
			w.paint(composerScreen(t, 90, 26))
			if phase == "approve" {
				typeText(w, "/Add run.test")
				keyboard(w, tcell.KeyEnter)
				keyboard(w, tcell.KeyCtrlS)
				if w.confirm == nil {
					t.Fatal("missing approval", w.notice)
				}
			}
			external := e.Source + " "
			if err := os.WriteFile(e.Path, []byte(external), 0600); err != nil {
				t.Fatal(err)
			}
			if phase == "approve" {
				typeText(w, "y")
			} else {
				typeText(w, "/")
			}
			if w.notice != revisionChanged || w.mods.events != nil || string(mustRead(t, e.Path)) != external {
				t.Fatal("failed to reject changed file", w.notice)
			}
		})
	}
}

func TestOfflineRevisionRejectsForms(t *testing.T) {
	w, e := withMod(t, previewExample(), nil)
	w.draft.set("/mod edit " + e.ID)
	w.submit()
	if w.menu == builderMenu || w.draft.text() == "" || !strings.Contains(w.notice, "agent") {
		t.Fatal("form entered offline revision", w.notice)
	}
}
