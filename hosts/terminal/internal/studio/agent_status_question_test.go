package studio

import "testing"

func TestAgentStatusQuestion(t *testing.T) {
	for _, text := range []string{
		"What are my agents doing?", "Which agents are running?", "Show agent activity", "Show running agents",
		" Please show running agents. ", "PLEASE SHOW AGENT ACTIVITY!", "please, which agents are running?", "What are my agents doing",
	} {
		if !agentStatusQuestion(text) {
			t.Errorf("missed status question %q", text)
		}
	}
	for _, text := range []string{
		"", "/agents", "/show running agents", "Build an agent monitor", "Build a Mod that monitors my running agents",
		"What are my agents doing in main.go?", "Which agents are running in this code?", "Show agent activity in the source",
		"Show running agents and stop them", "What are my agents doing? Then edit the dashboard", "Show agent activity\nShow running agents",
		"Show agent\nactivity", "Show agents", "Why does Show running agents fail?",
	} {
		if agentStatusQuestion(text) {
			t.Errorf("claimed unrelated instruction %q", text)
		}
	}
}
