package studio

import (
	"strings"
	"testing"
)

func TestParseLayoutImport(t *testing.T) {
	for _, tc := range []struct{ text, path, name string }{
		{"Import layout", "", ""},
		{"Please import layout.", "", ""},
		{"Import layout team.json as Morning Review", "team.json", "Morning Review"},
		{"Import layout from team.json", "team.json", ""},
		{"Import layout team.json", "team.json", ""},
		{"  PLEASE import layout FROM ~/My Files/Équipe  As-is.JSON AS QA-2.1.  ", "~/My Files/Équipe  As-is.JSON", "QA-2.1"},
	} {
		if path, name, matched, err := parseLayoutImport(tc.text); !matched || path != tc.path || name != tc.name || err != nil {
			t.Errorf("%q returned %q %q %v %v", tc.text, path, name, matched, err)
		}
	}
	for _, text := range []string{"Import layouts", "Import layout.json", "Import workflow template", "How do I import layout Daily?", "/layout", "Export layout Daily"} {
		if path, name, matched, err := parseLayoutImport(text); matched || path != "" || name != "" || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}

func TestLayoutImportCorrection(t *testing.T) {
	for _, text := range []string{
		"Import layout from", "Import layout: private.json", "Import layout as Morning", "Import layout from as Morning",
		"Import layout private.json as", "Import layout from private.json as .", "Import layout private.json as A as B",
		"Import layout from from private.json", "Import layout private.json from other.json", "Import layout private.json as ../Private",
		"Import layout private.json as New  Layout", "Import layout private.json as " + strings.Repeat("x", 41),
		"Import layout private.json and run tests", "Import layout private.json as Daily then publish", "Import layout private.json. Execute",
		"Import layout private.json && publish", "Import layout private.json; publish", "Import layout private.json | echo",
		"Import layout private.json\nrun", "Import layout private\u202e.json", "Import layout private/ as Morning", "Import layout " + strings.Repeat("a", 4097),
	} {
		if path, name, matched, err := parseLayoutImport(text); !matched || path != "" || name != "" || err == nil || strings.Contains(strings.ToLower(err.Error()), "private") || len(err.Error()) > 100 {
			t.Errorf("unsafe correction for %.65q", text)
		}
	}
}
