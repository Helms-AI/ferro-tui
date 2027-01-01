package studio

import (
	"strings"
	"testing"
)

func TestParseModDiagnosis(t *testing.T) {
	for text, want := range map[string]string{
		"Diagnose Mod Release gate":           "Release gate",
		"Is Mod Release gate working?":        "Release gate",
		"Why is Mod Release gate disabled?":   "Release gate",
		"Why is Mod Release gate paused?":     "Release gate",
		"Why isn’t Mod Release gate working?": "Release gate",
		"Why isn't Mod release-gate working?": "release-gate",
		"  Please DIAGNOSE Mod Équipe  QA.  ": "Équipe  QA",
		"is mod daily-report working":         "daily-report",
	} {
		if name, matched, err := parseModDiagnosis(text); !matched || name != want || err != nil {
			t.Errorf("%q returned %q %t %v", text, name, matched, err)
		}
	}
	for _, text := range []string{
		"Diagnose Mod", "Diagnose Mod: Private", "Diagnose Mod Private then repair", "Diagnose Mod Private and disable it", "Diagnose Mod Private; run tests", "Diagnose Mod Private\nrun", "Diagnose Mod Private\u202e", "Diagnose Mod " + strings.Repeat("x", 81),
		"Is Mod working?", "Why is Mod paused?", "Why isn’t Mod Private and Other working?",
	} {
		if name, matched, err := parseModDiagnosis(text); !matched || name != "" || err == nil || strings.Contains(err.Error(), "Private") {
			t.Errorf("missing safe correction for %.60q", text)
		}
	}
	for _, text := range []string{
		"Why is Mod Release gate slow?", "Is Mod Release gate working in production?", "Why is module loading paused?", "Diagnose model errors", "Diagnose mod.json", "How can I diagnose Mod Daily?", "Which Mods are paused?", "Is Mod Daily available?", "/mod diagnose Daily",
	} {
		if name, matched, err := parseModDiagnosis(text); matched || name != "" || err != nil {
			t.Errorf("claimed %q", text)
		}
	}
}
