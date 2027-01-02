package studio

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestOutlineQuestionGuard(t *testing.T) {
	for _, change := range []string{"file", "provider"} {
		t.Run(change, func(t *testing.T) {
			m, err := mod.Dashboard("Quality", []mod.Component{
				{Kind: "text", Value: "private dashboard content"},
				{Kind: "button", Action: "test", Label: "private custom label"},
			})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name = "quality", "Quality"
			w, e := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			keyboard(w, tcell.KeyF2)
			entries, err := w.modCatalog().Scan(t.Context(), []string{"codex", "claude"}, nil)
			if err != nil || len(entries) != 1 {
				t.Fatal(err, entries)
			}
			w.receiveMods(modEvent{done: true, entries: entries})
			w.agents = []agent.Provider{{ID: "codex", Name: "Codex"}, {ID: "claude", Name: "Claude Code"}}
			w.prefs.Agent = "codex"
			calls := make(chan agent.Request, 3)
			w.parallel.stream = func(_ context.Context, r agent.Request, emit func(string)) error { calls <- r; emit("ok"); return nil }
			defer w.parallel.stop()
			w.draft.set("private unsent draft")
			w.attachmentName, w.attachment = "private file", "private attachment"
			check := func() {
				t.Helper()
				if len(calls) != 0 || w.parallel.busy() || w.busy != "" || len(w.history) != 0 || len(w.runs.latest) != 0 || w.draft.text() != "private unsent draft" || w.attachmentName != "private file" || w.attachment != "private attachment" {
					t.Fatal("dispatched work or changed Chat context", w.notice)
				}
			}
			w.inspectDashboard(entries[0])
			screen := composerScreen(t, 100, 28)
			w.paint(screen)
			keyboard(w, tcell.KeyEnd)
			w.paint(screen)
			if !strings.Contains(screenText(screen), "▌ Run tests") {
				t.Fatal("expected selected button", screenText(screen))
			}
			typeText(w, "a")
			f := w.parallel.form
			proposal := w.query.text()
			if w.menu != "Ask agents" || w.confirm != nil || !f.include || f.context.label != "Dashboard component" || !strings.Contains(f.context.body, "Run tests") || strings.TrimSpace(proposal) == "" || strings.Contains(f.context.body+proposal, "private") {
				t.Fatal("missing scoped component question", w.menu, w.notice, f.context, proposal)
			}
			check()
			typeText(w, " Explain risks.")
			keyboard(w, tcell.KeyEnter)
			if w.confirm == nil || w.approval != sendApproval || !strings.Contains(w.question, proposal) || !strings.Contains(w.question, "Explain risks.") || !strings.Contains(w.question, "Run tests") || strings.Contains(w.question, "private") || strings.Contains(w.question, e.Path) {
				t.Fatal("missing isolated review", w.question, w.notice)
			}
			check()
			switch change {
			case "file":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "provider":
				w.prefs.Agent = "claude"
			}
			typeText(w, "y")
			finishSideRequests(t, w)
			check()
			if w.confirm != nil || w.notice == "" {
				t.Fatal("stale approval did not expire with guidance", w.notice)
			}
		})
	}
}
