package mod_test

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestSelectedFieldOrder(t *testing.T) {
	c, _ := catalog(t)
	src, err := mod.TextWorkflow("Review", []string{"Branch", "Reviewer", "Status"})
	if err != nil {
		t.Fatal(err)
	}
	src.ID, src.Name = "review", "Review"
	if err := c.Create(t.TempDir(), src); err != nil {
		t.Fatal(err)
	}
	e := one(t, c)
	dest, err := mod.TextWorkflow("Weekly", []string{"Branch"})
	if err != nil {
		t.Fatal(err)
	}
	var d mod.Draft
	if err := d.Push(dest); err != nil {
		t.Fatal(err)
	}
	for _, labels := range [][]string{nil, {}, {"status", "Status"}, {"Reviewer", "Unknown"}} {
		if err := d.AddSelectedWorkflowFields(e, labels); err == nil || d.Revision() != 1 {
			t.Fatal("accepted invalid selection")
		}
	}
	if err := d.AddSelectedWorkflowFields(e, []string{"status", "Reviewer"}); err != nil {
		t.Fatal(err)
	}
	got, _ := d.Current()
	if len(got.Fields) != 3 || got.Fields[1].ID != "status" || got.Fields[2].ID != "reviewer" || d.Revision() != 2 {
		t.Fatal("lost selected order")
	}
}
