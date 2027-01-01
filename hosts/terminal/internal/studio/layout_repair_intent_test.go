package studio

import (
	"strings"
	"testing"
)

func TestParseLayoutRepair(t *testing.T) {
	for _, tc := range []struct{ text, name, from, to string }{
		{"Repair layout Agent room: Replace Mod missing-monitor with release-gate", "Agent room", "missing-monitor", "release-gate"},
		{" Please repair saved layout QA_2.1: REPLACE MOD old_2 WITH Mod daily-3. ", "QA_2.1", "old_2", "daily-3"},
		{"Repair layout X: Replace Mod a with " + strings.Repeat("b", 48), "X", "a", strings.Repeat("b", 48)},
	} {
		if name, from, to, matched, err := parseLayoutRepair(tc.text); !matched || err != nil || name != tc.name || from != tc.from || to != tc.to {
			t.Errorf("%q returned %q %q %q %v %v", tc.text, name, from, to, matched, err)
		}
	}
	for _, text := range []string{
		"Repair layout", "Repair layout: Replace Mod a with b", "Repair saved layout Private", "Repair layout Private Replace Mod a with b",
		"Repair layout ../Private: Replace Mod a with b", "Repair layout Private  Daily: Replace Mod a with b",
		"Repair layout Private and publish: Replace Mod a with b", "Repair layout Private: Replace Mod a with b then run",
		"Repair layout Private: Replace a with b", "Repair layout Private: Replace Mod a with Mod", "Repair layout Private: Replace Mod a with",
		"Repair layout Private: Replace Mod A with b", "Repair layout Private: Replace Mod a with B", "Repair layout Private: Replace Mod a with ../b",
		"Repair layout Private: Replace Mod 1a with b", "Repair layout Private: Replace Mod a with " + strings.Repeat("b", 49),
		"Repair layout Private: Replace Mod a\nwith b", "Repair layout Private: Replace Mod a with b; publish",
	} {
		if name, from, to, matched, err := parseLayoutRepair(text); !matched || err == nil || name != "" || from != "" || to != "" || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
	for _, text := range []string{"Repair layout.css", "Repair layouts", "Repair Mod Pulse", "Inspect layout Agent room", "How do I repair layout Agent room?"} {
		if name, from, to, matched, err := parseLayoutRepair(text); matched || err != nil || name != "" || from != "" || to != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
