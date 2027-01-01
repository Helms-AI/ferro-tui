package mod_test

import (
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestThemeContract(t *testing.T) {
	c := mod.ThemeCapabilities()
	if c.Version != 1 || len(c.Themes) < 1 {
		t.Fatal("missing theme catalog")
	}
	seen := make(map[mod.ThemeID]bool)
	for _, theme := range c.Themes {
		if theme.ID == "" || theme.Name == "" || seen[theme.ID] {
			t.Fatal("invalid theme descriptor")
		}
		seen[theme.ID] = true
	}
	if !seen["cobalt"] || !seen["high-contrast"] {
		t.Fatal("missing built-in themes")
	}
	c.Themes[0].Name = "changed"
	if mod.ThemeCapabilities().Themes[0].Name == "changed" {
		t.Fatal("catalog aliases source")
	}
}
