package main

import (
	"strings"
	"testing"
)

func TestContractSummaryRoutes(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"mod", "contracts"}); err != nil {
		t.Fatal(err)
	}
	for _, route := range []string{"mod capabilities", "mod form-capabilities", "mod task-capabilities", "mod pane-capabilities", "mod pack-capabilities", "mod workflow-capabilities"} {
		if !strings.Contains(out.String(), route) {
			t.Errorf("missing %s", route)
		}
	}
}
