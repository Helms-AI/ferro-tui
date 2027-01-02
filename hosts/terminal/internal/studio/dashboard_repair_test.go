package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestWorkflowLinkDiagnosis(t *testing.T) {
	w, form := workflowLookupFixture(t)
	m, err := mod.Dashboard("Quality", []mod.Component{{Kind: "navigate", Value: "workflow:brief"}, {Kind: "navigate", Value: "workflow:old-gate"}, {Kind: "navigate", Value: "dashboard:absent"}})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "quality", "Quality"
	if err := w.modCatalog().Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	entries, err := w.modCatalog().Scan(t.Context(), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.receiveMods(modEvent{done: true, entries: entries})
	w.layout, w.focus = node{Pane: "chat"}, 0
	w.draft.set("Diagnose Mod Quality")
	w.submit()
	s := composerScreen(t, 60, 22)
	target := w.modNamed(form.ID)
	for _, want := range []string{"Ready", "Disabled", "Ambiguous"} {
		switch want {
		case "Disabled":
			target.Disabled = true
		case "Ambiguous":
			w.mods.entries = append(w.mods.entries, *target)
		}
		w.paint(s)
		text := screenText(s)
		if !strings.Contains(text, "Dashboard links") || !strings.Contains(text, "absent · Missing") || !strings.Contains(text, "brief · "+want) || !strings.Contains(text, "old-gate · Missing") || !strings.Contains(text, "Workflow links") || strings.Contains(text, "private") || strings.Contains(text, form.Path) {
			t.Fatal(text)
		}
	}
}

func TestRelinkWorkflowLocally(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.draft.set("Edit dashboard Quality: Add a link to workflow old-gate")
	w.submit()
	b := &w.mods.builder
	if b.history.Revision() != 2 {
		t.Fatal(w.notice)
	}
	typeText(w, "Replace workflow link old-gate with release-gate")
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 3 || b.preview.entry.View[1].Value != "workflow:release-gate" {
		t.Fatal(b.turns, w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if b.preview.entry.View[1].Value != "workflow:old-gate" || !e.Current() || w.confirm != nil || len(w.history) > 0 || w.busy != "" {
		t.Fatal(w.notice)
	}
}

func TestDashboardRepairGuidance(t *testing.T) {
	w, e := offlineRevisionFixture(t, "chat")
	w.draft.set("Edit dashboard Quality: Add a link to dashboard old-gate")
	w.submit()
	b := &w.mods.builder
	if b.history.Revision() != 2 {
		t.Fatal(w.notice)
	}
	typeText(w, "Replace dashboard link old-gate with project-explorer")
	keyboard(w, tcell.KeyEnter)
	if b.history.Revision() != 3 || b.preview.entry.View[1].Value != "dashboard:project-explorer" {
		t.Fatal(b.turns, w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if b.preview.entry.View[1].Value != "dashboard:old-gate" || !e.Current() || w.busy != "" || w.confirm != nil {
		t.Fatal(w.notice)
	}
}
