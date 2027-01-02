package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestOpenLocalTemplatePack(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	templates, err := mod.DashboardTemplates()
	if err != nil {
		t.Fatal(err)
	}
	w.draft.set("keep this note")
	w.openTemplatePack(templates)
	if w.menu != templatePackMenu {
		t.Fatal("missing picker", w.menu)
	}
	typeText(w, "tool")
	keyboard(w, tcell.KeyEnter)
	b := &w.mods.builder
	if w.menu != builderMenu || b.preview.entry.Title != "Tool Readiness" || b.preview.sectionExample != "" || w.draft.text() != "keep this note" || b.request.Prompt != "" || len(w.mods.entries) > 0 {
		t.Fatal("expected a private independent preview", w.menu, w.notice)
	}
}
func TestTemplateFileField(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.menuAt("Mods")
	manageOption(t, w, "Open template file")
	s := composerScreen(t, 40, 14)
	w.paint(s)
	text := screenText(s)
	if !strings.Contains(text, "Path") || !strings.Contains(text, "Enter Open") || strings.Contains(text, "Enter Save") {
		t.Fatal(text)
	}
}
