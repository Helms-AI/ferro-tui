package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestFormChangeSummary(t *testing.T) {
	preview := func() mod.Manifest {
		t.Helper()
		m, err := mod.PullRequestReviewTemplate()
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	before := preview()
	for _, tc := range []struct {
		name, want string
		edit       func(*mod.Manifest)
	}{
		{"template", "Template changed", func(m *mod.Manifest) { m.Template += " private instructions" }},
		{"label", "Fields changed", func(m *mod.Manifest) { m.Fields[0].Label = "private label" }},
		{"option", "Fields changed", func(m *mod.Manifest) { m.Fields[1].Options[0] = "private choice" }},
		{"kind", "Fields changed", func(m *mod.Manifest) { m.Fields[0].Kind = "toggle" }},
		{"order", "Fields changed", func(m *mod.Manifest) { m.Fields[0], m.Fields[1] = m.Fields[1], m.Fields[0] }},
		{"button", "Button changed", func(m *mod.Manifest) { m.Commands[0].Label = "private button" }},
		{"defaults", "Preview updated", func(m *mod.Manifest) { m.Fields[0].Default = "private default" }},
		{"combined", "Template changed · Fields changed · Button changed · Title changed", func(m *mod.Manifest) {
			m.Template += " private text"
			m.Fields[0].Label = "private field"
			m.Commands[0].Label = "private button"
			m.Title = "private title"
		}},
		{"count", "Fields 3 → 4", func(m *mod.Manifest) {
			m.Fields = append(m.Fields, mod.Field{ID: "extra", Kind: "text", Label: "private extra"})
			m.Template += " {extra}"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			after := preview()
			tc.edit(&after)
			if err := mod.Validate(after); err != nil {
				t.Fatal(err)
			}
			if got := designSummary(before, after); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
