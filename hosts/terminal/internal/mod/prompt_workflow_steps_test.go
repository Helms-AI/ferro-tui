package mod_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestPromptWorkflowSteps(t *testing.T) {
	const first = "  Read π.\n\tNote risks.  "
	single, err := mod.PromptWorkflow(first)
	if err != nil {
		t.Fatal(err)
	}
	got, err := mod.PromptWorkflowSteps([]string{first})
	if err != nil || !reflect.DeepEqual(got, single) {
		t.Fatal("single prompt changed", err)
	}
	prompts := []string{first, "Plan edits.", first}
	before := slices.Clone(prompts)
	want, err := mod.PromptWorkflow("1. " + first + "\n\n2. Plan edits.\n\n3. " + first)
	if err != nil {
		t.Fatal(err)
	}
	got, err = mod.PromptWorkflowSteps(prompts)
	if err != nil || !reflect.DeepEqual(got, want) || !slices.Equal(prompts, before) {
		t.Fatal("step content, order or form changed", err)
	}
}

func TestPromptWorkflowStepsBoundaries(t *testing.T) {
	limit := mod.FormCapabilities().MaxTemplateBytes
	prompts := strings.Split("a b c d e f g h i j", " ")
	prefix := "1. a\n\n2. b\n\n3. c\n\n4. d\n\n5. e\n\n6. f\n\n7. g\n\n8. h\n\n9. i\n\n10. "
	prompts[9] = strings.Repeat("x", limit-len(workflowFields)-len(prefix)-2) + "é"
	got, err := mod.PromptWorkflowSteps(prompts)
	if err != nil || got.Template != prefix+prompts[9]+workflowFields {
		t.Fatal("at-limit numbered prompt rejected or truncated", err)
	}
	prompts[9] += "x"
	for name, steps := range map[string][]string{
		"nil": nil, "empty": {}, "first blank": {"", "private"}, "middle blank": {"private", " \n\t", "final"}, "last blank": {"private", " "},
		"slot": {"private", "{target}"}, "control": {"private\x00", "later"}, "invalid UTF-8": {"private", "\xff"},
		"numbering overhead": prompts, "escaped JSON": {strings.Repeat("<", 1500), strings.Repeat("&", 1500)},
		"oversized step": {"private", strings.Repeat("x", 2*limit)}, "oversized count": slices.Repeat([]string{"x"}, 2*limit),
	} {
		t.Run(name, func(t *testing.T) {
			m, err := mod.PromptWorkflowSteps(steps)
			if err == nil || !reflect.DeepEqual(m, mod.Manifest{}) || strings.Contains(strings.ToLower(err.Error()), "private") || len(err.Error()) > 96 || strings.ContainsAny(err.Error(), "\n\x1b") {
				t.Fatalf("expected safe, atomic refusal: %v", err)
			}
		})
	}
}
