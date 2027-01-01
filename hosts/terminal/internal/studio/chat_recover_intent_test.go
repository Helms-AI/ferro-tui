package studio

import (
	"strings"
	"testing"
)

func TestRecoverModIntent(t *testing.T) {
	for text, want := range map[string]string{
		"Recover Mod Pulse":                      "Pulse",
		"  Please RECOVER mod Nightly Report.  ": "Nightly Report",
		"Recover Mod build-and-test_3":           "build-and-test_3",
		"Recover Mod " + strings.Repeat("é", 40): strings.Repeat("é", 40),
	} {
		if got, matched, err := parseRecoverMod(text); !matched || got != want || err != nil {
			t.Errorf("%q: got %q matched=%t err=%v", text, got, matched, err)
		}
	}
}

func TestRecoverModCorrection(t *testing.T) {
	for _, text := range []string{"Recover Mod", "Please recover Mod.", "Recover Mod: Private", "Recover Mod ?", "Recover Mod Private\nnotes", "Recover Mod Private/other", "Recover Mod Private and run tests", "Recover Mod Private then save", "Recover Mod Private; reboot", "Recover Mod " + strings.Repeat("é", 41)} {
		if name, matched, err := parseRecoverMod(text); name != "" || !matched || err == nil || !strings.Contains(err.Error(), "Recover Mod") || strings.Contains(err.Error(), "Private") {
			t.Errorf("expected a private local correction for %q", text)
		}
	}
}

func TestRecoverModProse(t *testing.T) {
	for _, text := range []string{"Fix Mod Pulse", "Repair Mod Pulse", "Restore dashboard Pulse", "Recover module Pulse", "Recover Mod.go", "How do I recover Mod Pulse?", "/mod recover Pulse"} {
		if name, matched, err := parseRecoverMod(text); name != "" || matched || err != nil {
			t.Errorf("intercepted %q", text)
		}
	}
}
