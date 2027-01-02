package main

import (
	"strings"
	"testing"
)

func TestDiscoverWorkflowTemplateCommands(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{"mod workflow-capabilities", "mod check-workflow FILE"} {
		if !strings.Contains(out.String(), row+" [--json]") {
			t.Errorf("missing %s", row)
		}
		if err := app.modCommand(nil); err == nil || !strings.Contains(err.Error(), row) {
			t.Errorf("usage missing %s", row)
		}
	}
}
