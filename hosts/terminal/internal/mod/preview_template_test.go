package mod_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func previewExpansion(n int) (mod.Manifest, map[string]string) {
	m := sample("preview")
	m.Fields[0].ID = "x"
	m.Template = strings.Repeat("{x}", n)
	return m, map[string]string{"x": strings.Repeat("λ", 1024)}
}

func TestPreviewTemplateExpansion(t *testing.T) {
	m, values := previewExpansion(64)
	got, err := m.PreviewTemplate(values)
	if err != nil || got.Action != "render" || got.Template != strings.Repeat(values["x"], 64) {
		t.Fatal("128 KiB boundary rejected", err)
	}
	for _, s := range []string{"!" + m.Template, m.Template + "!"} {
		m.Template = s
		out, err := m.PreviewTemplate(values)
		var input *mod.InputError
		if !errors.As(err, &input) || input.Hint != "Shorten inputs · 128 KiB limit" || input.FieldID != "" || err.Error() != "Mod output exceeds 128 KiB" || !reflect.DeepEqual(out, mod.Invocation{}) {
			t.Fatal("expected existing output limit with no partial result", err)
		}
	}
	m.Fields = append(m.Fields, mod.Field{ID: "other", Label: "Other", Kind: "text"})
	values["other"] = "bad\n"
	var input *mod.InputError
	if _, err := m.PreviewTemplate(values); !errors.As(err, &input) || input.FieldID != "other" {
		t.Fatal("unused fields must still validate first", err)
	}
	delete(values, "other")
	values["missing"] = "unknown"
	if _, err := m.PreviewTemplate(values); err == nil || err.Error() != `unknown Mod input "missing"` {
		t.Fatal("unknown input check lost", err)
	}
}

func TestPreviewTemplateLiteralSubstitution(t *testing.T) {
	m := sample("preview")
	m.Template = "λ {{name}} {Name} {name}{name} {user name} { name }"
	m.Fields[0].Default = "$1{name}"
	got, err := m.PreviewTemplate(nil)
	if err != nil || got.Template != "λ {$1{name}} {Name} $1{name}$1{name} {user name} { name }" {
		t.Fatal("unexpected recursive or literal expansion", err)
	}
}

func benchmarkOversizedPreview(b *testing.B) {
	m, values := previewExpansion(mod.FormCapabilities().MaxTemplateBytes / 3)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := m.PreviewTemplate(values); err == nil {
			b.Fatal("oversized preview accepted")
		}
	}
}

func TestPreviewTemplateAllocationBound(t *testing.T) {
	result := testing.Benchmark(benchmarkOversizedPreview)
	// Allow for regexp pool churn under -race, while staying below two output buffers.
	if n := result.AllocedBytesPerOp(); n > 64<<10 {
		t.Fatalf("oversized preview allocates %d bytes per render", n)
	}
}

func BenchmarkPreviewTemplate(b *testing.B) {
	b.Run("oversized", benchmarkOversizedPreview)
	b.Run("ordinary", func(b *testing.B) {
		m := sample("preview")
		values := map[string]string{"name": "Ada"}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := m.PreviewTemplate(values); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("boundary", func(b *testing.B) {
		m, values := previewExpansion(64)
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if _, err := m.PreviewTemplate(values); err != nil {
				b.Fatal(err)
			}
		}
	})
}
