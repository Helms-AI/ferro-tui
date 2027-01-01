package studio

import (
	"strings"
	"testing"
)

func TestParsePaneRequest(t *testing.T) {
	for _, target := range builtins {
		for input, want := range map[string]string{
			"Use dashboard Pulse in " + target.Label:                                         "Pulse",
			" Please use dashboard QA and Review in " + strings.ToLower(target.Label) + ". ": "QA and Review",
			"Use dashboard team-2 in " + target.Label:                                        "team-2",
			"Show " + target.Label + " pane choices":                                         "",
			"Please restore built-in " + target.Label + ".":                                  "",
		} {
			pane, name, matched, err := parsePaneRequest(input)
			if target.ID == "status" && want == "" {
				if matched || err != nil {
					t.Errorf("shadowed Status route for %q", input)
				}
				if _, ok, err := parseStatusRequest(input); !ok || err != nil {
					t.Errorf("lost Status route for %q", input)
				}
				continue
			}
			if !matched || err != nil || pane.ID != target.ID || pane.Label != target.Label || name != want {
				t.Errorf("%q got %q %q %t %v", input, pane.ID, name, matched, err)
			}
		}
	}
	for _, want := range []string{"A", strings.Repeat("x", 80), "Best in Show"} {
		if _, name, matched, err := parsePaneRequest("Use dashboard " + want + " in Tools"); !matched || err != nil || name != want {
			t.Errorf("bad name %q", want)
		}
	}
}

func TestParsePaneRequestCorrection(t *testing.T) {
	for _, input := range []string{
		"Use dashboard in Tools", "Use dashboard: Private in Chat", "Use dashboard : Private in Tools",
		"Use dashboard Private in Tools then save", "Use dashboard Private in Chat in Project",
		"Use dashboard Private\nNotes in Status", "Use dashboard " + strings.Repeat("x", 81) + " in Review",
		"Show Tools pane choices then save", "Restore built-in Project; Private",
	} {
		if _, name, matched, err := parsePaneRequest(input); !matched || name != "" || err == nil || strings.Contains(err.Error(), "Private") || !strings.Contains(err.Error(), "Try") {
			t.Errorf("missing local correction for %q", input)
		}
	}
}

func TestParsePaneRequestProse(t *testing.T) {
	for _, input := range []string{
		"How do I use dashboard Pulse in Tools?", "Use dashboard components in the website",
		"Use dashboard styles in tools.go", "Use dashboard Pulse in Toolbox", "Use dashboard Pulse in files",
		"Restore built-in tooltips", "Show tools in the app", "Use form Greeting in Status", "/mod tools",
	} {
		if _, name, matched, err := parsePaneRequest(input); matched || name != "" || err != nil {
			t.Errorf("claimed unrelated request %q", input)
		}
	}
}
