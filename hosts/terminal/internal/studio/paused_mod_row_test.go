package studio

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestPausedModRow(t *testing.T) {
	const private = "private details /secret/place"
	named := mod.Manifest{Name: "Team report"}
	healthy := mod.Binding{Provider: "codex"}
	broken := mod.Binding{Provider: "claude", Problem: private, Path: private}
	for _, tc := range []struct {
		name          string
		entry         mod.Entry
		label, detail string
	}{
		{"healthy", mod.Entry{Manifest: named, Bindings: []mod.Binding{healthy}}, "", ""},
		{"disabled", mod.Entry{Manifest: named, Disabled: true, Problem: private, Bindings: []mod.Binding{broken}}, "", ""},
		{"registration", mod.Entry{Manifest: named, Problem: private, Bindings: []mod.Binding{broken}}, "Team report", "Mod paused"},
		{"provider", mod.Entry{Manifest: named, Bindings: []mod.Binding{healthy, broken}}, "Team report", "Claude Code paused"},
		{"multiple", mod.Entry{Manifest: named, Bindings: []mod.Binding{broken, {Provider: "codex", Problem: private}}}, "Team report", "2 providers paused"},
		{"unrecognized", mod.Entry{Manifest: named, Bindings: []mod.Binding{{Provider: private, Problem: private}}}, "Team report", "Provider paused"},
		{"unreadable", mod.Entry{Path: "/private/work/Greeting/mod.json", Problem: private}, "Greeting/mod.json", "Mod paused"},
		{"cli", mod.Entry{Path: "/private/bin/tool.ferro-mod.json", CLI: true, Problem: private}, "tool.ferro-mod.json", "Mod paused"},
		{"unsafe directory", mod.Entry{Path: "/private/Hi\nthere/mod.json", Problem: private}, "Hi there/mod.json", "Mod paused"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			label, detail, paused := pausedModRow(tc.entry)
			if label != tc.label || detail != tc.detail || paused != (tc.label != "") {
				t.Fatalf("row %q, %q, paused %v", label, detail, paused)
			}
		})
	}
}
