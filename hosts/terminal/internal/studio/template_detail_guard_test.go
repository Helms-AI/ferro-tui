package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestTemplateDetailsEmptySearch(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	m, err := mod.Dashboard("Setup", []mod.Component{{Kind: "navigate", Value: "workflow:setup"}})
	if err != nil {
		t.Fatal(err)
	}
	w.openTemplatePack([]mod.Manifest{m})
	typeText(w, "absent")
	keyboard(w, tcell.KeyTab)
	if w.menu != templatePackMenu || w.query.text() != "absent" {
		t.Fatal(w.menu)
	}
	keyboard(w, tcell.KeyCtrlU)
	w.notice = "private notice"
	keyboard(w, tcell.KeyTab)
	s := composerScreen(t, 52, 16)
	w.paint(s)
	text := screenText(s)
	if !strings.Contains(text, "Workflow · setup · Missing") || strings.Contains(text, "private notice") || strings.Contains(text, "Opens · Workflow") {
		t.Fatal(text)
	}
}
