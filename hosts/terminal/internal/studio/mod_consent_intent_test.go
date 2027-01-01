package studio

import (
	"strings"
	"testing"
)

func TestParseModConsent(t *testing.T) {
	for _, tc := range []struct {
		text, name string
		grant      bool
	}{
		{"Grant Chat access to Mod Release gate", "Release gate", true},
		{"Revoke Chat access for Mod Release gate", "Release gate", false},
		{"Revoke Chat access from Mod Release gate", "Release gate", false},
		{"  Please GRANT Chat access to Mod Équipe  QA.  ", "Équipe  QA", true},
		{"Please revoke chat access from mod daily-check.", "daily-check", false},
	} {
		if name, grant, matched, err := parseModConsent(tc.text); !matched || err != nil || name != tc.name || grant != tc.grant {
			t.Errorf("%q got %q %t %t %v", tc.text, name, grant, matched, err)
		}
	}
	for _, text := range []string{
		"Grant Chat access to Mod", "Revoke Chat access from Mod.", "Grant Chat access to Mod: Private", "Grant Chat access Mod Private",
		"Grant Chat access from Mod Private", "Revoke Chat access to Mod Private", "Grant Chat access to Mod Private and run tests",
		"Revoke Chat access for Mod Private then disable it", "Grant Chat access to Mod Private; execute", "Grant Chat access to Mod Private\nother",
		"Grant Chat access to Mod Private\u202e", "Revoke Chat access for Mod " + strings.Repeat("x", 81),
	} {
		if name, grant, matched, err := parseModConsent(text); name != "" || grant || !matched || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing safe correction for %.70q", text)
		}
	}
	for _, text := range []string{"Enable Mod Daily in Chat", "Disable Mod Daily for Chat", "How do I grant Chat access to Mod Daily?", "Grant Chat access to contributors", "Revoke Chat access for models", "Grant Chat access to mod.json", "/mod help", "Grant Mod Daily access"} {
		if name, grant, matched, err := parseModConsent(text); name != "" || grant || matched || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
