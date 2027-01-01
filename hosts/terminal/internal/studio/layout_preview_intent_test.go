package studio

import (
	"strings"
	"testing"
)

func TestParseLayoutPreview(t *testing.T) {
	for text, want := range map[string]string{
		"Preview layout Morning Review":              "Morning Review",
		"Preview saved layout Chat":                  "Chat",
		" Please PREVIEW saved layout QA_2.1-Beta. ": "QA_2.1-Beta",
		"Preview saved layout Of Interest":           "Of Interest",
		"Preview layout " + strings.Repeat("a", 40):  strings.Repeat("a", 40),
	} {
		if name, matched, err := parseLayoutPreview(text); name != want || !matched || err != nil {
			t.Errorf("%q returned %q %v %v", text, name, matched, err)
		}
	}
	for _, text := range []string{
		"Preview layout", "Preview saved layout: Private", "Preview layout ../Private", "Preview layout Private  One",
		"Preview layout " + strings.Repeat("x", 41), "Preview layout Private and run tests", "Preview layout Private then publish",
		"Preview saved layout Private; send", "Preview layout Private. Open project", "Preview layout Private\nOne", "Preview layout Private\u202e",
	} {
		if name, matched, err := parseLayoutPreview(text); name != "" || !matched || err == nil || !strings.Contains(err.Error(), "Preview layout") || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
	for _, text := range []string{
		"Preview layout of this web page", "Please preview layout in the app", "Preview layout for mobile", "Preview layout on iOS",
		"Preview layout.css", "Preview layouts", "Can you preview layout Morning Review?", "Preview previous workflow Daily", "Inspect layout Daily", "/load Morning Review",
	} {
		if name, matched, err := parseLayoutPreview(text); name != "" || matched || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
