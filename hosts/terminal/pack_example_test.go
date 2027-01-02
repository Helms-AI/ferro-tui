package main

import (
	"path/filepath"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestExampleTeamDashboardPack(t *testing.T) {
	path, err := filepath.Abs("../../docs/examples/team-dashboards.json")
	if err != nil {
		t.Fatal(err)
	}
	templates, err := mod.LoadDashboardTemplates(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != 2 || templates[0].Title != "Release Watch" || templates[1].Title != "Mod operations" {
		t.Fatal("example order changed")
	}
	for i, action := range []string{"test", "render"} {
		if len(templates[i].Commands) != 1 || templates[i].Commands[0].Action != action {
			t.Fatal("unexpected derived command", i)
		}
	}
}
