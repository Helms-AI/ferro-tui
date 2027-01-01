package studio

import (
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestFormDesignInstructionsContract(t *testing.T) {
	c := mod.FormContract{
		SchemaVersion: 7, FieldKinds: []string{"number", "select"}, MaxFields: 9,
		MaxOptions: 23, MaxTemplateBytes: 3210, RenderAction: "display",
	}
	prompt := formDesignInstructions(c)
	for _, part := range []string{"schema 7", "1 to 9 fields", "number, select", `"kind":"number"`, "1 to 23 distinct", "3210 bytes", "display"} {
		if !strings.Contains(prompt, part) {
			t.Errorf("missing %q", part)
		}
	}
	for _, stale := range []string{"12 fields", "64 options", "8192 bytes", `"kind":"text"`, "toggle"} {
		if strings.Contains(prompt, stale) {
			t.Errorf("stale capability %q", stale)
		}
	}
}

func TestFormDesignInstructionsIsolation(t *testing.T) {
	prompt := formDesignInstructions(mod.FormCapabilities())
	for _, part := range []string{"Only use the description below", "Do not access files, tools, programs, or the network", "Never specify actions, paths, permissions or programs", "48", "hyphens", "80 bytes", "16 KiB", "{id}"} {
		if !strings.Contains(prompt, part) {
			t.Errorf("missing %q", part)
		}
	}
	if !strings.HasSuffix(prompt, "\nDescription\n") {
		t.Fatal("request missing description boundary")
	}
	for _, line := range strings.Split(prompt, "\n") {
		if strings.HasPrefix(line, "{") {
			if _, err := decodeModDesign(line); err != nil {
				t.Fatal("invalid form example", err)
			}
			return
		}
	}
	t.Fatal("missing form example")
}
