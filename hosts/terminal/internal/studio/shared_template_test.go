package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSharedTemplateStep(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	base, err := mod.TextWorkflow("Launch", []string{"Objective", "Owner"})
	if err != nil || !w.previewFormTemplate(base) {
		t.Fatal(err)
	}
	matched, err := w.localDraftEdit("Add workflow template mission-planning as a step reusing matching fields")
	next, _ := w.mods.builder.history.Current()
	if !matched || err != nil || len(next.Fields) != 5 || next.Fields[0].ID != "objective" {
		t.Fatal("expected one common objective", err)
	}
}
