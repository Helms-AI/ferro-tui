package studio

import "testing"

func TestPausedModsRequest(t *testing.T) {
	for _, text := range []string{"Which Mods are paused?", "Show broken Mods", "Show paused Mods", "Which Mods need attention?", "  please show PAUSED mods.  "} {
		if !pausedModsRequest(text) {
			t.Errorf("missed local guide request %q", text)
		}
	}
	for _, text := range []string{"Show broken modules", "Show paused Mods and fix them", "Which Mods need attention in the code?", "Why are my Mods paused?", "Show paused Mods\nrun tests", "/mod paused", "Fix Mod Greeting", "Recover Mod Greeting"} {
		if pausedModsRequest(text) {
			t.Errorf("intercepted unrelated request %q", text)
		}
	}
}
