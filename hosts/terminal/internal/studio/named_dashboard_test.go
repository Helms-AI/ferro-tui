package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestNamedDashboardTemplatesComposeOffline(t *testing.T) {
	w, template := templatePreviewFixture(t)
	for _, name := range []string{"Alpha", "Beta"} {
		if !w.previewDashboardTemplate(template) {
			t.Fatal(w.notice)
		}
		keyboard(w, tcell.KeyCtrlS)
		keyboard(w, tcell.KeyCtrlE)
		keyboard(w, tcell.KeyCtrlU)
		typeText(w, name)
		keyboard(w, tcell.KeyEnter) // Name
		keyboard(w, tcell.KeyEnter) // Folder
		keyboard(w, tcell.KeyEnter) // Menu
		if w.mods.wizard.step == 4 {
			keyboard(w, tcell.KeyEnter) // Default position
		}
		if w.menu != wizardMenu || w.mods.wizard.step != 5 || w.modNamed(modID(name)) != nil {
			t.Fatal("expected review before registration", name, w.notice)
		}
		keyboard(w, tcell.KeyEnter)
		finishRevisionScan(t, w)
		saved := w.modNamed(modID(name))
		if saved == nil || saved.Name != name || !reflect.DeepEqual(saved.View, template.View) {
			t.Fatal("expected independent template registration", name, w.notice)
		}
		if saved.Title != name {
			t.Errorf("wizard name %q saved as dashboard title %q", name, saved.Title)
		}
	}
	source := *w.modNamed("beta")
	if !w.reviseMod(*w.modNamed("alpha")) {
		t.Fatal(w.notice)
	}
	b := &w.mods.builder
	const self = "Add saved dashboard Alpha as a section"
	typeText(w, self)
	keyboard(w, tcell.KeyEnter)
	if !strings.Contains(w.notice, "itself") || b.history.Revision() != 1 || b.instruction.text() != self {
		t.Fatal("expected self-import to be rejected locally", w.notice)
	}
	keyboard(w, tcell.KeyCtrlU)
	typeText(w, "Add saved dashboard Beta as a section")
	keyboard(w, tcell.KeyEnter)
	draft, ok := b.history.Current()
	if !ok || b.history.Revision() != 2 || len(draft.View) != len(template.View)+1 {
		t.Fatal("expected independent saved dashboard as section", w.notice)
	}
	section := draft.View[len(template.View)]
	if section.Kind != "group" || section.Label != "Beta" || !reflect.DeepEqual(section.Children, source.View) {
		t.Fatal("expected a copy of Beta under its own title", section)
	}
	keyboard(w, tcell.KeyCtrlS)
	if w.confirm == nil {
		t.Fatal("missing revision review", w.notice)
	}
	typeText(w, "y")
	finishRevisionScan(t, w)
	alpha := w.modNamed("alpha")
	if alpha == nil || alpha.Title != "Alpha" || !reflect.DeepEqual(alpha.View, draft.View) {
		t.Fatal("composed dashboard did not persist", w.notice)
	}
	if string(mustRead(t, source.Path)) != source.Source || w.draft.text() != "private draft" || w.busy != "" || len(w.runs.latest) > 0 {
		t.Fatal("composition changed the source, chat draft or execution state")
	}
}
