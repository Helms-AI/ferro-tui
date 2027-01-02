package mod_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestFormCapabilities(t *testing.T) {
	want := mod.FormContract{SchemaVersion: 1, FieldKinds: []string{"text", "toggle", "select"}, MaxFields: 12, MaxOptions: 64, MaxTemplateBytes: 8192, MaxReviewQuestionBytes: 240, RenderAction: "render"}
	got := mod.FormCapabilities()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("form capabilities = %+v, want %+v", got, want)
	}
	for _, kind := range got.FieldKinds {
		m := draftForm("Report")
		m.SchemaVersion = got.SchemaVersion
		m.Commands[0].Action = got.RenderAction
		m.Fields[0].Kind = kind
		if kind != "select" {
			m.Fields[0].Options = nil
		}
		var d mod.Draft
		if err := d.Push(m); err != nil {
			t.Errorf("advertised kind %q rejected: %v", kind, err)
		}
	}
	got.FieldKinds[0] = "private"
	got.RenderAction = "build"
	if !reflect.DeepEqual(mod.FormCapabilities(), want) {
		t.Fatal("caller changed the contract")
	}
	m := draftForm("Report")
	m.Fields[0].Kind = got.FieldKinds[0]
	if mod.Validate(m) == nil {
		t.Fatal("unknown field accepted")
	}
	m = draftForm("Report")
	m.Commands[0].Action = got.RenderAction
	var d mod.Draft
	if mod.Validate(m) != nil || d.Push(m) == nil {
		t.Fatal("ordinary command must remain valid outside render-only drafts")
	}
}

func TestFormCapabilitiesLimits(t *testing.T) {
	c := mod.FormCapabilities()
	if c.MaxFields < 1 || c.MaxOptions < 1 || c.MaxTemplateBytes < 1 {
		t.Fatal("missing form limits")
	}
	m := draftForm("Report")
	m.Fields[0].Options = nil
	for i := range c.MaxOptions {
		m.Fields[0].Options = append(m.Fields[0].Options, fmt.Sprintf("Choice %d", i))
	}
	for i := 1; i < c.MaxFields; i++ {
		m.Fields = append(m.Fields, mod.Field{ID: fmt.Sprintf("key%d", i), Kind: "text", Label: "Text"})
	}
	m.Template = strings.Repeat("é", c.MaxTemplateBytes/2)
	var d mod.Draft
	if err := d.Push(m); err != nil {
		t.Fatal("limits rejected", err)
	}
	for _, limit := range []string{"fields", "options", "bytes"} {
		t.Run(limit, func(t *testing.T) {
			over, _ := d.Current()
			switch limit {
			case "fields":
				over.Fields = append(over.Fields, mod.Field{ID: "extra", Kind: "text", Label: "Extra"})
			case "options":
				over.Fields[0].Options = append(over.Fields[0].Options, "Extra")
			case "bytes":
				over.Template += "x"
			}
			if mod.Validate(over) == nil {
				t.Fatal("validator exceeded advertised limit")
			}
		})
	}
}
