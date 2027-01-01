package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestLocalFormGuide(t *testing.T) {
	for _, question := range []string{"What can form Mods do?", "/mod forms"} {
		p := newPointerTest(t, "Chat")
		w := p.workspace
		w.agents = nil
		w.attachment = "private"
		w.draft.set(question)
		w.submit()
		if w.menu != "Form Mods" || w.busy != "" || len(w.history) != 0 {
			t.Fatal("missing local guide", w.notice)
		}
		p.screen.SetSize(40, 14)
		typeText(w, "report")
		p.paint(p.screen)
		if len(w.options()) != 1 || !strings.Contains(screenText(p.screen), "Status report") || !strings.Contains(screenText(p.screen), "Enter Draft") {
			t.Fatal(screenText(p.screen))
		}
		keyboard(w, tcell.KeyEnter)
		if w.menu != "" || w.draft.text() != "Build me a status report form" || w.attachment != "private" || w.mods.builder.history.Revision() != 0 {
			t.Fatal("selection must only stage an example")
		}
		w.submit()
		if w.mods.builder.history.Revision() != 1 || w.mods.builder.stage != builderChat {
			t.Fatal(w.notice)
		}
	}
}
func TestFormGuideCompletion(t *testing.T) {
	w := newPointerTest(t, "Chat").workspace
	typeText(w, "/mod for")
	keyboard(w, tcell.KeyTab)
	if strings.TrimSpace(w.draft.text()) != "/mod forms" || !w.localDashboardRequest("What can form Mods do?") {
		t.Fatal("missing form routing", w.draft.text())
	}
}
func TestFormGuideDoesNotShadowInstalledMod(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Forms", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.menuAt("")
	if !w.modChat("/mod forms") || w.menu == "Form Mods" || w.active().Mod != e.ID {
		t.Fatal("installed Mod lost precedence")
	}
}

func TestFormGuideKeepsSelectionThroughReload(t *testing.T) {
	w, e := withMod(t, modWizard{name: "Daily", menu: "Mods"}.manifest(), nil)
	t.Cleanup(w.mods.stop)
	w.menuAt("")
	w.modChat("What can form Mods do?")
	typeText(w, "Edit Daily")
	if len(w.options()) != 1 {
		t.Fatal("missing saved form")
	}
	w.mods.entries = nil
	keyboard(w, tcell.KeyEnter)
	if w.draft.text() != "Edit my saved form "+e.ID || w.menu != "" || w.mods.builder.history.Revision() != 0 {
		t.Fatal("catalog change redirected selection", w.draft.text())
	}
}

func TestGuideSelectionCannotFollowReplacement(t *testing.T) {
	for _, id := range []string{"other", "daily"} {
		t.Run(id, func(t *testing.T) {
			w, _ := withMod(t, modWizard{name: "Daily", menu: "Mods"}.manifest(), nil)
			t.Cleanup(w.mods.stop)
			w.menuAt("")
			w.modChat("What can form Mods do?")
			typeText(w, "Edit Daily")
			keyboard(w, tcell.KeyEnter)
			m := modWizard{name: "Daily", menu: "Mods"}.manifest()
			m.ID = id
			other, _ := withMod(t, m, nil)
			t.Cleanup(other.mods.stop)
			w.mods.entries = other.mods.entries
			w.submit()
			if w.menu != "" || w.mods.builder.original != nil || w.notice == "" || w.draft.text() == "" {
				t.Fatal("replacement opened from stale guide", w.menu, w.notice)
			}
		})
	}
}
