package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

func TestPackTabsStayLocal(t *testing.T) {
	for _, tc := range []struct{ request, hint string }{
		{"Please add all pack templates as tabs.", "Duplicate link"},
		{"Add all pack templates as tabs then save", "Try"},
	} {
		w, _ := templatePreviewFixture(t)
		var pack []mod.Manifest
		for i, title := range []string{"One", "Two", "Three"} {
			target := "agents.status"
			if i == 1 {
				target = "layouts.saved"
			}
			m, err := mod.Dashboard(title, []mod.Component{{Kind: "navigate", Value: target}})
			if err != nil {
				t.Fatal(err)
			}
			pack = append(pack, m)
		}
		w.openTemplatePack(pack)
		keyboard(w, tcell.KeyEnter)
		b := &w.mods.builder
		b.instruction.set(tc.request)
		if !w.localBuilderAction() || !strings.Contains(w.notice, tc.hint) || b.history.Revision() != 1 || b.instruction.text() != tc.request || w.confirm != nil || b.request.Prompt != "" {
			t.Errorf("expected unchanged local draft with %q, got %q", tc.hint, w.notice)
		}
	}
}
