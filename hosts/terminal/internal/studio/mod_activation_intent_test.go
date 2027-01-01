package studio

import (
	"strings"
	"testing"
)

func TestParseModActivation(t *testing.T) {
	for _, tc := range []struct {
		text, name string
		enable     bool
	}{
		{"Enable Mod Release gate", "Release gate", true},
		{"Disable Mod Release gate", "Release gate", false},
		{"  Please ENABLE Mod weekly-review.  ", "weekly-review", true},
		{"Please disable Mod Équipe  QA.", "Équipe  QA", false},
		{"Enable Mod Chat exporter", "Chat exporter", true},
	} {
		if name, enable, matched, err := parseModActivation(tc.text); name != tc.name || enable != tc.enable || !matched || err != nil {
			t.Errorf("%q got %q %t %t %v", tc.text, name, enable, matched, err)
		}
	}
	for _, text := range []string{
		"Enable Mod Private in Chat", "Disable Mod Private FOR CHAT.", "Enable Mod Private chat access",
		"Please enable Mod Private for use in Chat", "Disable Mod chat permissions for Private", "Enable Mod Private in  Chat and run it",
	} {
		if name, enable, matched, err := parseModActivation(text); !matched || name != "" || enable || err == nil || strings.Contains(err.Error(), "Private") || !strings.Contains(err.Error(), "Chat access") || !strings.Contains(err.Error(), "F9") {
			t.Errorf("missing separate Chat access guidance for %q", text)
		}
	}
	for _, text := range []string{
		"Enable Mod", "Please disable Mod.", "Enable Mod: Private", "Enable Mod Private..", "Disable Mod Private and publish", "Enable Mod Private then run tests", "Disable Mod Private; build", "Enable Mod Private\nrun", "Disable Mod Private\u202e",
	} {
		if name, enable, matched, err := parseModActivation(text); !matched || name != "" || enable || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing local correction for %q", text)
		}
	}
	for _, text := range []string{"Enable module logging", "Disable model selection", "Enable mods", "Enable Mod.json", "How can I enable Mod Daily?", "Disable Chat history", "/mod enable Daily", "Enable a button in Chat"} {
		if name, enable, matched, err := parseModActivation(text); matched || name != "" || enable || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
