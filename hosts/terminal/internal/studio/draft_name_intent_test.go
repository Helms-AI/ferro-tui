package studio

import (
	"strings"
	"testing"
)

func TestRequestedDraftName(t *testing.T) {
	for text, want := range map[string]string{
		"Name this workflow Release gate":           "Release gate",
		"Rename this form to Deployment report":     "Deployment report",
		"Rename this dashboard X":                   "X",
		"Name this Mod X":                           "X",
		"Rename it to X":                            "X",
		"Please rename this workflow to CI-Gate 2.": "CI-Gate 2",
		"  NAME this form Résumé  ":                 "Résumé",
		"Name this Mod " + strings.Repeat("a", 64):  strings.Repeat("a", 64),
	} {
		if name, matched, err := requestedDraftName(text); name != want || !matched || err != nil {
			t.Errorf("%q got %q, %v, %v", text, name, matched, err)
		}
	}
	for _, text := range []string{
		"Name this workflow", "Rename this dashboard to.", "Rename it to", "Name this Mod: Private", "Name this Mod ../Private", "Rename this form to Private and save it", "Rename it to Private then publish",
		"Name this workflow Private; deploy", "Rename this form to Private\nrun", "Name this dashboard Private\u202e", "Name this Mod " + strings.Repeat("a", 65),
	} {
		if name, matched, err := requestedDraftName(text); name != "" || !matched || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing local correction for %q", text)
		}
	}
	for _, text := range []string{
		"Rename it", "Rename the first field", "Name this module Alpha", "Name this workflow.yml", "Can you rename this dashboard?", "Rename this function to report", "Name this form field Owner", "Rename this dashboard button to Build", "How do I name this Mod?", "Rename item to X",
	} {
		if name, matched, err := requestedDraftName(text); name != "" || matched || err != nil {
			t.Errorf("intercepted %q", text)
		}
	}
}
