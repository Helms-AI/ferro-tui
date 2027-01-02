package studio

import (
	"os"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func priorWorkflowFixture(t *testing.T) (*workspace, mod.Entry) {
	t.Helper()
	w, e := workflowLookupFixture(t)
	w.layout, w.focus = node{Pane: "chat"}, 0
	source := strings.Replace(e.Source, "private instructions", "current instructions", 1)
	if err := w.modCatalog().Save(e.Path, e.Digest, source); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil || len(entries) != 1 || !entries[0].CanRestore {
		t.Fatal("missing workflow history", err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	return w, entries[0]
}

func TestCompareWorkflowFromChat(t *testing.T) {
	for _, request := range []string{"Compare workflow Weekly Review", "Please preview previous workflow brief."} {
		w, e := priorWorkflowFixture(t)
		w.mods.forms[e.ID].fields["target"].set("private answer")
		w.draft.set(request)
		if !w.localDashboardRequest(request) {
			t.Errorf("follow-up not protected: %q", request)
		}
		keyboard(w, tcell.KeyEnter)
		b := &w.mods.builder
		if w.menu != builderMenu || w.draft.text() != "" || b.history.Revision() != 2 || !strings.HasPrefix(b.preview.entry.Template, "private instructions") {
			t.Errorf("missing previous workflow for %q: %s", request, w.notice)
			continue
		}
		if b.preview.form.fields["target"].text() != "" {
			t.Fatal("live answer copied into preview")
		}
		keyboard(w, tcell.KeyCtrlZ)
		if b.preview.entry.Template != e.Template {
			t.Fatal("missing current design")
		}
		keyboard(w, tcell.KeyCtrlY)
		if !strings.HasPrefix(b.preview.entry.Template, "private instructions") {
			t.Fatal("redo lost prior design")
		}
		if !e.Current() || w.attachment != "private notes" || w.mods.forms[e.ID].fields["target"].text() != "private answer" || len(w.history) > 0 || w.busy != "" || w.confirm != nil || b.request.Prompt != "" || b.replies != nil {
			t.Fatal("preview changed the workflow or sent a request")
		}
	}
}

func TestCompareWorkflowGuards(t *testing.T) {
	for _, scenario := range []string{"unavailable", "pending", "provider", "stale", "missing", "compound", "malformed"} {
		t.Run(scenario, func(t *testing.T) {
			w, e := priorWorkflowFixture(t)
			text := "Compare workflow brief"
			switch scenario {
			case "unavailable":
				w.mods.entries[0].CanRestore = false
			case "pending":
				w.chat.queue = []followUp{{}}
			case "provider":
				w.agents = []agent.Provider{{ID: "claude", Name: "Claude Code"}}
				w.prefs.Agent = "claude"
			case "stale":
				if err := os.WriteFile(e.Path, []byte(e.Source+" "), 0600); err != nil {
					t.Fatal(err)
				}
			case "missing":
				text = "Compare workflow Private"
			case "compound":
				text = "Compare workflow Private and save it"
			case "malformed":
				text = "Preview previous workflow: Private"
			}
			w.draft.set(text)
			w.notice = ""
			if !w.localDashboardRequest(text) || !w.modChat(text) || w.notice == "" || strings.Contains(w.notice, "Private") || w.menu != "" || w.draft.text() != text || w.attachment != "private notes" || w.mods.builder.history.Revision() != 0 || w.busy != "" {
				t.Fatal("missing local correction or lost draft", w.notice)
			}
		})
	}
}
