package mod_test

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestCopiedWorkflowHeading(t *testing.T) {
	c, _ := catalog(t)
	m, err := mod.TextWorkflow("Daily", []string{"Owner"})
	if err != nil {
		t.Fatal(err)
	}
	m.ID, m.Name = "daily", "Daily"
	if err = c.Create(t.TempDir(), m); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	copy, err := e.FormTemplate("Weekly")
	if err != nil || !strings.HasPrefix(copy.Template, "## Weekly\n") || !e.Current() {
		t.Fatal("copy heading", copy.Template, err)
	}
}
