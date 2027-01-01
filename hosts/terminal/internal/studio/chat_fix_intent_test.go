package studio

import "testing"

func TestChatFixIntent(t *testing.T) {
	for input, want := range map[string]string{
		"Fix Mod Pulse":                              "Pulse",
		"Fix manifest for Mod Pulse":                 "Pulse",
		"Please fix Mod Team Greeting.":              "Team Greeting",
		"  FIX manifest for MOD build-and-test_2.  ": "build-and-test_2",
	} {
		if name, ok := chatFixIntent(input); !ok || name != want {
			t.Errorf("%q got %q, matched=%v", input, name, ok)
		}
		if _, matched, _ := parseRepairMod(input); matched {
			t.Errorf("binding repair intercepted %q", input)
		}
	}
}

func TestChatFixIntentLeavesOtherRequests(t *testing.T) {
	for _, input := range []string{
		"Repair Mod Pulse", "Fix module Pulse", "Fix Mod.go", "How do I fix Mod Pulse?", "Fix manifest parsing", "Fix Mod loading in this app", "Fix Mod Pulse and run tests", "Fix manifest for Mod Pulse then restart", "Fix Mod Pulse\nrun tests", "Fix Mod Pulse: update its source", "/mod edit Pulse",
	} {
		if name, matched := chatFixIntent(input); matched || name != "" {
			t.Errorf("intercepted %q as %q", input, name)
		}
	}
}
