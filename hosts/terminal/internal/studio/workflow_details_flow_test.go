package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowDetailsFlow(t *testing.T) {
	m, err := mod.StatusReportTemplate()
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "release-gate", "Release checks"
	m.ReviewQuestion = "Which blockers remain?"
	m.Template = "private template {subject} {status} {notes}"
	m.Fields[0].Default = "private default"
	w, saved := withMod(t, m, nil)
	t.Cleanup(w.mods.stop)
	w.mods.forms[saved.ID].fields["notes"].set("private answer")
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.prefs.Agent = "offline"
	w.agents = nil
	const request = "Show my saved workflows"
	w.draft.set(request)
	w.attachment = "private attachment"
	keyboard(w, tcell.KeyEnter)
	typeText(w, saved.ID)
	local := func() {
		t.Helper()
		if w.draft.text() != request || w.attachment != "private attachment" || w.busy != "" || w.parallel.busy() || w.confirm != nil || len(w.history) != 0 || len(w.runs.latest) != 0 || !saved.Current() {
			t.Fatal("unexpected dispatch, write or lost Chat", w.notice)
		}
	}
	selected := func() {
		t.Helper()
		local()
		if rows := w.options(); w.menu != "Saved workflows" || w.query.text() != saved.ID || len(rows) != 1 || rows[w.choice].label != saved.Name {
			t.Fatal("expected filtered saved workflow", w.menu, w.notice)
		}
	}
	selected()
	keyboard(w, tcell.KeyTab)
	if w.menu != "Workflow details" {
		t.Fatal("expected details for saved workflow", w.menu, w.notice)
	}
	local()
	s := composerScreen(t, 100, 36)
	w.paint(s)
	text := screenText(s)
	for _, hidden := range []string{"private", "{subject}", "{status}", "{notes}"} {
		if strings.Contains(text, hidden) {
			t.Fatal("details exposed defaults, answers, attachments or template")
		}
	}
	for _, cue := range []string{saved.Name, "Subject · Text", "Status · Choice", "Notes · Text", m.ReviewQuestion} {
		if !strings.Contains(text, cue) {
			t.Errorf("missing %q in workflow details", cue)
		}
	}
	keyboard(w, tcell.KeyEscape)
	selected()
	keyboard(w, tcell.KeyTab)
	keyboard(w, tcell.KeyEnter)
	local()
	if w.menu != "" || w.active().Mod != saved.ID || w.mods.forms[saved.ID].values()["notes"] != "private answer" {
		t.Fatal("expected original saved form with live answers", w.menu, w.notice)
	}
}
