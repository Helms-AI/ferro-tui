package studio

import (
	"strings"
	"testing"
)

func TestParseLayoutExport(t *testing.T) {
	for _, tc := range []struct{ text, name, path string }{
		{"Export layout Morning Review to team.json", "Morning Review", "team.json"},
		{"Export layout Morning Review", "Morning Review", ""},
		{" Please EXPORT layout QA-2.1 TO ~/My Team/Équipe  View.json. ", "QA-2.1", "~/My Team/Équipe  View.json"},
		{"Export layout How-to to ../How-to.json", "How-to", "../How-to.json"},
		{"Export layout " + strings.Repeat("a", 40), strings.Repeat("a", 40), ""},
	} {
		name, path, matched, err := parseLayoutExport(tc.text)
		if !matched || err != nil || name != tc.name || path != tc.path {
			t.Errorf("%q got %q %q %t %v", tc.text, name, path, matched, err)
		}
	}
}

func TestLayoutExportCorrection(t *testing.T) {
	for _, text := range []string{
		"Export layout", "Export layout: Private", "Export layout to private.json", "Export layout Private to", "Export layout Private to to other.json", "Export layout Private to private.json to other.json",
		"Export layout ../Private", "Export layout Private  Team", "Export layout " + strings.Repeat("x", 41), "Export layout Private and run tests", "Export layout Private to private.json then send",
		"Export layout Private to private.json; publish", "Export layout Private to private.json | echo", "Export layout Private to private.json && run", "Export layout Private to private/", "Export layout Private to private.json\nrun",
		"Export layout Private to private\u202e.json", "Export layout Private to " + strings.Repeat("a", 4097),
	} {
		name, path, matched, err := parseLayoutExport(text)
		if !matched || name != "" || path != "" || err == nil || strings.Contains(strings.ToLower(err.Error()), "private") || len(err.Error()) > 100 {
			t.Errorf("unsafe correction for %.65q", text)
		}
	}
	for _, text := range []string{"Export layout.json", "Export layouts", "How do I export layout Daily?", "Open layout Daily", "Export workflow Daily", "Export dashboard Daily", "/layout"} {
		if name, path, matched, err := parseLayoutExport(text); matched || name != "" || path != "" || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
