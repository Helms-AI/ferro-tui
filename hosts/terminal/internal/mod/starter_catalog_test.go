package mod_test

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"testing"
)

func TestStarterCatalog(t *testing.T) {
	catalog := mod.WorkflowStarters()
	if catalog.Version != 1 || catalog.FormSchema != mod.FormCapabilities().SchemaVersion || len(catalog.Starters) < 4 {
		t.Fatal("missing versioned catalog")
	}
	seen := make(map[string]bool)
	for _, s := range catalog.Starters {
		if s.ID == "" || seen[s.ID] || s.Title == "" || s.Detail == "" || s.Prompt == "" {
			t.Fatal("invalid descriptor", s)
		}
		seen[s.ID] = true
	}
	catalog.Starters[0].ID = ""
	if mod.WorkflowStarters().Starters[0].ID == "" {
		t.Fatal("shared mutable catalog")
	}
}

func TestStarterDraft(t *testing.T) {
	for _, name := range []string{"Status report", "Greeting", "Pull request review", "Mission planning"} {
		m, err := mod.StarterDraft(name, "Weekly")
		if err != nil || m.Title != "Weekly" || m.ID != "preview" || len(m.Commands) != 1 || m.Commands[0].Action != "render" || len(m.Fields) == 0 {
			t.Fatal("missing independent render draft", name, err)
		}
		var d mod.Draft
		if err := d.Push(m); err != nil {
			t.Fatal(err)
		}
		m.Fields[0].Label = ""
		next, err := mod.StarterDraft(name, "Weekly")
		if err != nil || next.Fields[0].Label == "" {
			t.Fatal("shared fields", name)
		}
	}
	if _, err := mod.StarterDraft("Greeting", ""); err == nil {
		t.Error("blank draft title")
	}
}
