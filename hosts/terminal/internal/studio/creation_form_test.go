package studio

import (
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestFormReviewDetailsRenderOnly(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Mods"}.manifest()
	m.Template = "private template {name}"
	m.Fields[0].Default = "private answer"
	m.Fields = append(m.Fields, mod.Field{ID: "team", Label: "Équipe", Kind: "select", Options: []string{"private option", "other"}})
	summary := strings.Join(formReviewDetails(m), "\n")
	for _, part := range []string{"Render only", "Greet", "Your name", "Text", "Équipe", "Choice"} {
		if !strings.Contains(summary, part) {
			t.Errorf("missing %q in %q", part, summary)
		}
	}
	if strings.Contains(summary, "private") || strings.Contains(summary, "Approval required") {
		t.Fatal("disclosed private content or misrepresented a render-only form")
	}
}

func TestFormReviewDetailsHostApproval(t *testing.T) {
	m := modWizard{name: "Checks", menu: "Mods", kind: 1}.manifest()
	m.Commands[1].Label = "Display info"
	rows := formReviewDetails(m)
	for _, want := range []string{"Check project · On selection", "Run tests · Approval required", "Build project · Approval required", "Filter diagnostics · Text", "Failures only · Toggle"} {
		if !slices.Contains(rows, want) {
			t.Errorf("missing %q in %q", want, rows)
		}
	}
	if strings.Contains(strings.Join(rows, "\n"), "Render only") {
		t.Fatal("hid host actions")
	}
}

func TestFormReviewDetailsMixed(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Mods"}.manifest()
	m.Commands = append(m.Commands, mod.Command{ID: "tool", Label: "Run helper", Action: "exec", Program: "private-program", Args: []string{"private argument"}})
	summary := strings.Join(formReviewDetails(m), "\n")
	if !strings.Contains(summary, "Local program") || !strings.Contains(summary, "Approval required") || !strings.Contains(summary, "Greet") || strings.Contains(summary, "Render only") || strings.Contains(summary, "private") {
		t.Fatal("missing mixed capabilities or disclosed program details")
	}
}

func TestFormReviewQuestionDisclosure(t *testing.T) {
	m := modWizard{name: "Greeting", menu: "Mods"}.manifest()
	m.ReviewQuestion = "What needs review?"
	summary := strings.Join(formReviewDetails(m), "\n")
	if !strings.Contains(summary, m.ReviewQuestion) || !strings.Contains(summary, "Approval required") {
		t.Fatal("missing optional agent review disclosure", summary)
	}
}
