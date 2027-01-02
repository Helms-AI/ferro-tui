package studio

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestNameFormStarterInChat(t *testing.T) {
	for _, tc := range []struct {
		request, name string
		kind          int
	}{
		{"Create a status report form called Daily Brief", "Daily Brief", 2},
		{"Build me a greeting form named Team Hello.", "Team Hello", 0},
	} {
		w, _ := templatePreviewFixture(t)
		w.attachment = "private"
		w.draft.set(tc.request)
		w.submit()
		m, ok := w.mods.builder.history.Current()
		if !ok || w.menu != builderMenu || m.Title != tc.name || w.mods.builder.request.Prompt != "" || w.attachment != "private" {
			t.Fatal("missing named local draft", w.notice)
		}
		keyboard(w, tcell.KeyCtrlS)
		expected := modWizard{name: tc.name, kind: tc.kind, menu: "Mods"}.manifest()
		if w.menu != wizardMenu || !reflect.DeepEqual(w.mods.wizard.manifest(), expected) || !w.localDashboardRequest(tc.request) {
			t.Fatal("wizard and Chat differ")
		}
	}
}
func TestNamedFormCorrectionStaysLocal(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Daily", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	for _, name := range []string{e.Name, "", "../other", "Team and run tests", strings.Repeat("a", 65)} {
		text := "Create a status report form called " + name
		w.draft.set(text)
		if !w.modChat(text) || w.menu == builderMenu || w.notice == "" || w.draft.text() != text {
			t.Fatal("missing local correction", name)
		}
	}
}
