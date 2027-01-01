package mod_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestDraftParameterize(t *testing.T) {
	before := draftForm("Review")
	before.Fields[0].Default = "Blocked"
	before.Submit = "Preview"
	before.Template = "Review 東京–β ({status}).\nKeep 東京–Β intact."
	var d mod.Draft
	if err := d.Push(before); err != nil {
		t.Fatal(err)
	}
	if err := d.Parameterize("東京–β", "Target - Branch"); err != nil {
		t.Fatal(err)
	}
	want := before
	want.Fields = append(want.Fields, mod.Field{ID: "target_branch", Kind: "text", Label: "Target - Branch"})
	want.Template = "Review {target_branch} ({status}).\nKeep 東京–Β intact."
	check := func(m mod.Manifest, revision uint64) {
		t.Helper()
		if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, m) || d.Revision() != revision {
			t.Fatalf("unexpected preview at revision %d", revision)
		}
	}
	check(want, 2)
	current, _ := d.Current()
	out, err := current.PreviewTemplate(map[string]string{"target_branch": "feature/{status}"})
	if err != nil || out.Action != "render" || out.Template != "Review feature/{status} (Blocked).\nKeep 東京–Β intact." {
		t.Fatal("unexpected substitution", err)
	}
	if !d.Undo() {
		t.Fatal("missing undo")
	}
	check(before, 3)
	if !d.Redo() {
		t.Fatal("missing redo")
	}
	check(want, 4)
}

func TestDraftParameterizeGuards(t *testing.T) {
	var empty mod.Draft
	if empty.Parameterize("abc", "Field") == nil || empty.Revision() != 0 {
		t.Fatal("missing draft accepted")
	}
	form := func(template string) mod.Manifest {
		m := draftForm("Example")
		m.Template = template
		return m
	}
	base := form("private {status} notes")
	conflict := form("private {status}")
	conflict.Fields[0].Label = "Release Owner"
	full := base
	for i := 1; i < mod.FormCapabilities().MaxFields; i++ {
		id := string(rune('a' + i))
		full.Fields = append(full.Fields, mod.Field{ID: id, Label: id, Kind: "text"})
	}
	long := form("A" + strings.Repeat("x", mod.FormCapabilities().MaxTemplateBytes-1))
	for _, tc := range []struct {
		name           string
		before         mod.Manifest
		literal, label string
	}{
		{"dashboard", removalPreview(t, dashboardView()), "Ready", "Owner"},
		{"missing", base, "absent", "Owner"},
		{"empty", base, "", "Owner"},
		{"blank", form("A   B"), "   ", "Owner"},
		{"control", form("private\nnotes"), "private\n", "Owner"},
		{"multiple", form("private private"), "private", "Owner"},
		{"overlap", form("ababa"), "aba", "Owner"},
		{"whole slot", base, "{status}", "Owner"},
		{"inside slot", base, "tat", "Owner"},
		{"starts inside", base, "us} notes", "Owner"},
		{"ends inside", base, "private {sta", "Owner"},
		{"includes slot", base, "private {status} notes", "Owner"},
		{"nested braces", form("Review {Private}"), "Private", "Owner"},
		{"duplicate ID", conflict, "private", "Status"},
		{"duplicate label", conflict, "private", "Release owner"},
		{"bad field", base, "private", "123"},
		{"control label", base, "private", "Owner\nprivate"},
		{"field limit", full, "private", "Owner"},
		{"template limit", long, "A", "Owner"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var d mod.Draft
			if d.Push(tc.before) != nil || d.Push(draftForm("Later")) != nil || !d.Undo() {
				t.Fatal("invalid fixture")
			}
			err := d.Parameterize(tc.literal, tc.label)
			if err == nil || strings.Contains(strings.ToLower(err.Error()), "private") || len(err.Error()) > 96 {
				t.Fatalf("expected safe refusal: %v", err)
			}
			if got, ok := d.Current(); !ok || !reflect.DeepEqual(got, tc.before) || d.Revision() != 3 || !d.Redo() {
				t.Fatal("rejection changed history")
			}
		})
	}
}
