package main

import (
	"strings"
	"testing"
)

func TestStarterInspectionHelpAndPreview(t *testing.T) {
	app, out := testCLI(t)
	if err := app.run([]string{"--help"}); err != nil || !strings.Contains(out.String(), "mod starter-guide [ID] [--json]") {
		t.Fatal("missing combined guide help")
	}
	out.Reset()
	if err := app.run([]string{"mod", "starter-guide", "mission-planning"}); err != nil {
		t.Fatal(err)
	}
	for _, item := range []string{"Mission planning", "Objective", "Stop condition", "render"} {
		if !strings.Contains(out.String(), item) {
			t.Fatal("missing preview content", item)
		}
	}
}
