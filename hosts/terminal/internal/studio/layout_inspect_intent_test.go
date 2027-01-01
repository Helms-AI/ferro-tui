package studio

import (
	"strings"
	"testing"
)

func TestParseLayoutInspect(t *testing.T) {
	for text, want := range map[string]string{
		"Inspect layout Morning Review":              "Morning Review",
		"Check layout Morning Review":                "Morning Review",
		"  Please CHECK saved layout QA_2.1-Beta.  ": "QA_2.1-Beta",
		"Inspect saved layout Of Interest":           "Of Interest",
		"Inspect layout " + strings.Repeat("x", 40):  strings.Repeat("x", 40),
	} {
		if name, matched, err := parseLayoutInspect(text); name != want || !matched || err != nil {
			t.Errorf("%q returned %q %v %v", text, name, matched, err)
		}
	}
	for _, text := range []string{
		"Inspect layout", "Check saved layout: Private", "Check layout ../Private", "Inspect layout Private  One",
		"Inspect layout " + strings.Repeat("x", 41), "Check layout Private and run tests", "Inspect layout Private then publish",
		"Inspect saved layout Private; send", "Check layout Private. Open project", "Check layout Private\nOne", "Inspect layout Private\u202e",
	} {
		if name, matched, err := parseLayoutInspect(text); name != "" || !matched || err == nil || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
	for _, text := range []string{
		"Check layout of this web page", "Please inspect layout in the app", "Check layout for mobile", "Check layout on iOS",
		"Check layout.css", "Inspect layouts", "Can you check layout Morning Review?", "Inspect dashboard Morning Review", "/load Morning Review",
	} {
		if name, matched, err := parseLayoutInspect(text); name != "" || matched || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
