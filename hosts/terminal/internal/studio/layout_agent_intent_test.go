package studio

import (
	"strings"
	"testing"
)

func TestParseLayoutAgentRepair(t *testing.T) {
	for _, tc := range []struct{ text, name, from, to string }{
		{"Repair layout Agent room: Replace agent Claude Code with Codex", "Agent room", "claude", "codex"},
		{" Please repair saved layout QA_2.1: REPLACE AGENT Codex WITH agent Claude Code. ", "QA_2.1", "codex", "claude"},
		{"Repair layout Daily: Replace agent Ollama with Claude", "Daily", "ollama", "claude"},
	} {
		if name, from, to, matched, err := parseLayoutAgentRepair(tc.text); !matched || err != nil || name != tc.name || from != tc.from || to != tc.to {
			t.Errorf("%q returned %q %q %q %v %v", tc.text, name, from, to, matched, err)
		}
	}
	for _, text := range []string{
		"Repair layout: Replace agent Claude with Codex", "Repair layout ../Private: Replace agent Claude with Codex",
		"Repair layout Private and publish: Replace agent Claude with Codex", "Repair layout Private: Replace agent Claude with Codex then run",
		"Repair layout Private: Replace agent", "Repair layout Private: Replace agent Claude with agent", "Repair layout Private: Replace agent Claude with",
		"Repair layout Private: Replace agent Unknown with Codex", "Repair layout Private: Replace agent Codex with unknown",
		"Repair layout Private: Replace agent Claude\nwith Codex", "Repair layout Private: Replace agent Claude with Codex; publish",
	} {
		if name, from, to, matched, err := parseLayoutAgentRepair(text); !matched || err == nil || name != "" || from != "" || to != "" || strings.Contains(strings.ToLower(err.Error()), "private") {
			t.Errorf("unsafe correction for %q", text)
		}
	}
	for _, text := range []string{"Repair layout Daily: Replace Mod agent with codex", "Repair layout Daily: Replace Mod claude with Mod agent", "Repair saved layout Daily: Replace Mod bot with agent Claude", "Repair Mod Pulse", "Inspect layout Agent room", "How do I repair layout Agent room?"} {
		if name, from, to, matched, err := parseLayoutAgentRepair(text); matched || err != nil || name != "" || from != "" || to != "" {
			t.Errorf("claimed %q", text)
		}
	}
}
