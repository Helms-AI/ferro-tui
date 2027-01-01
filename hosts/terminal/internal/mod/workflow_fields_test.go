package mod_test

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"strings"
	"testing"
)

func TestAddWorkflowFields(t *testing.T) {
	for _, mode := range []string{"fresh", "placeholder", "too many"} {
		t.Run(mode, func(t *testing.T) {
			c, _ := catalog(t)
			src := sample("brief")
			src.Fields[0].Default = "private"
			src.Fields[0].Label = "Reviewer"
			if mode == "placeholder" {
				src.Fields[0].Label = "{owner}"
			}
			if err := c.Create(t.TempDir(), src); err != nil {
				t.Fatal(err)
			}
			e := one(t, c)
			dest, err := mod.TextWorkflow("Daily", []string{"Owner"})
			if err != nil {
				t.Fatal(err)
			}
			var d mod.Draft
			if err := d.Push(dest); err != nil {
				t.Fatal(err)
			}
			if mode == "too many" {
				for _, name := range strings.Fields("A B C D E F G H I J K") {
					if err := d.AddTextField(name); err != nil {
						t.Fatal(err)
					}
				}
			}
			rev := d.Revision()
			e.Fields[0].Label = "tampered"
			err = d.AddWorkflowFields(e)
			if mode != "fresh" {
				if err == nil || rev != d.Revision() {
					t.Fatal("unsafe or oversized composition accepted")
				}
				return
			}
			got, _ := d.Current()
			if err != nil || len(got.Fields) != 2 || got.Fields[1].ID != "name" || got.Fields[1].Default != "" || !strings.HasSuffix(got.Template, "**Reviewer**   {name}") || !d.Undo() || !d.Redo() {
				t.Fatal("expected verified field with stable identity", err)
			}
		})
	}
}
