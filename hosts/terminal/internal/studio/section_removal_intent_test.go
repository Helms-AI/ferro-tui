package studio

import (
	"strings"
	"testing"
)

func TestRequestedSectionRemoval(t *testing.T) {
	for text, want := range map[string]string{
		"Remove section Mod operations":             "Mod operations",
		" Please REMOVE section Release-Watch 2. ":  "Release-Watch 2",
		`Remove section "QA: Build and Test".`:      "QA: Build and Test",
		`Remove section "All"`:                      "All",
		"Remove section " + strings.Repeat("é", 40): strings.Repeat("é", 40),
	} {
		if got, matched, err := requestedSectionRemoval(text); !matched || err != nil || got != want {
			t.Errorf("%q got %q, matched=%t, err=%v", text, got, matched, err)
		}
	}
}

func TestRequestedSectionRemovalCorrection(t *testing.T) {
	for _, text := range []string{
		"Remove section", "Remove section.", "Remove section: Private", "Remove section all", "Remove section ALL .", "Remove section Private then save",
		"Remove section Private and Other", "Remove section Private; run", "Remove section Private\nnotes", "Remove section Private\u202e",
		`Remove section ""`, `Remove section "  "`, `Remove section "Private`, `Remove section "Private" or "Other"`,
		"Remove section " + strings.Repeat("é", 41),
	} {
		got, matched, err := requestedSectionRemoval(text)
		if got != "" || !matched || err == nil || !strings.Contains(err.Error(), "Remove section") || strings.Contains(err.Error(), "Private") {
			t.Errorf("expected local correction for %q", text)
		}
	}
}

func TestRequestedSectionRemovalOtherEdits(t *testing.T) {
	for _, text := range []string{"Remove Mod operations", "Remove the Last test metric", "Remove run.test", "Remove the Build button", "Remove link to Saved dashboards", "Remove sections from this code", "How can I remove section Alpha?", "Add pack template Alpha as a section", "Add saved dashboard Alpha as a section"} {
		if got, matched, err := requestedSectionRemoval(text); matched || got != "" || err != nil {
			t.Errorf("unexpected match for %q", text)
		}
	}
}
