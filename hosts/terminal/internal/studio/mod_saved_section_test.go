package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestImportSavedSection(t *testing.T) {
	w, _ := offlineRevisionFixture(t, "tools")
	templates, err := mod.DashboardTemplates()
	if err != nil || !w.previewDashboardTemplate(templates[0]) {
		t.Fatal(err, w.notice)
	}
	keyboard(w, tcell.KeyTab)
	b := &w.mods.builder
	typeText(w, "Add saved dashboard Quality as a section")
	keyboard(w, tcell.KeyEnter)
	m, _ := b.history.Current()
	if b.history.Revision() != 2 || m.View[len(m.View)-1].Label != "Build status" || b.instruction.text() != "" {
		t.Fatal("missing saved section", w.notice)
	}
	keyboard(w, tcell.KeyCtrlZ)
	if restored, ok := b.history.Current(); !ok || !reflect.DeepEqual(restored, templates[0]) {
		t.Fatal("expected one-step undo")
	}
	for _, text := range []string{"Add saved dashboard Unknown as a section", "Add saved dashboard Quality as a section then run tests"} {
		b.instruction.set(text)
		if !w.localBuilderAction() || b.history.Revision() != 3 || b.instruction.text() != text || w.notice == "" {
			t.Fatal("invalid import must stay local and editable", text)
		}
	}
}

func TestCannotImportOriginal(t *testing.T) {
	w, e := offlineRevisionFixture(t, "mod")
	w.reviseMod(e)
	b := &w.mods.builder
	b.instruction.set("Add saved dashboard quality as a section")
	if !w.localBuilderAction() || !strings.Contains(w.notice, "itself") || b.history.Revision() != 1 {
		t.Fatal(w.notice)
	}
}

func TestSavedSectionLiteralNames(t *testing.T) {
	for _, name := range []string{"Build and Test", "build-and-test"} {
		t.Run(name, func(t *testing.T) {
			m, err := mod.Dashboard("Build status", []mod.Component{{Kind: "button", Action: "build"}})
			if err != nil {
				t.Fatal(err)
			}
			m.ID, m.Name, m.Menu = "build-and-test", "Build and Test", "Team"
			w, _ := withMod(t, m, nil)
			t.Cleanup(w.mods.stop)
			t.Cleanup(w.mods.builder.stop)
			templates, err := mod.DashboardTemplates()
			if err != nil || !w.previewDashboardTemplate(templates[0]) {
				t.Fatal(err, w.notice)
			}
			w.mods.builder.instruction.set("Add saved dashboard " + name + " as a section")
			if !w.localBuilderAction() || w.mods.builder.history.Revision() != 2 {
				t.Fatal(w.notice)
			}
		})
	}
}
