package studio

import (
	"strings"
	"testing"
)

func TestAppendBundledWorkflowStep(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	w.modChat("Create a workflow called Launch using template mission-planning")
	b := &w.mods.builder
	for _, text := range []string{"Add workflow template git-dashboard as a step", "Add workflow template greeting as a step and save", "Add workflow template status-report as a step"} {
		matched, err := w.localDraftEdit(text)
		if !matched {
			t.Fatalf("not local: %s", text)
		}
		if strings.Contains(text, "status-report") {
			m, _ := b.history.Current()
			if err != nil || len(m.Fields) != 7 || !strings.Contains(m.Template, "## Status report") {
				t.Fatal("missing status report", err)
			}
		} else if err == nil || b.history.Revision() != 1 {
			t.Fatal("invalid step accepted")
		}
	}
}
