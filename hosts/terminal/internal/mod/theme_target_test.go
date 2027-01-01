package mod_test

import (
	"slices"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func TestThemeDestinations(t *testing.T) {
	for _, theme := range mod.ThemeCapabilities().Themes {
		id := mod.DestinationID("theme:" + theme.ID)
		label, ok := mod.DestinationLabel(id)
		if !ok || label != "Preview "+theme.Name {
			t.Errorf("missing target for %s", theme.ID)
			continue
		}
		board, err := mod.Dashboard("Palette", []mod.Component{{Kind: "navigate", Value: string(id)}})
		if err != nil || !slices.Contains(mod.DashboardDestinations(board), string(id)) {
			t.Fatal("missing theme in review", err)
		}
	}
	for _, invalid := range []string{"theme:", "theme:Cobalt", "theme:missing", "theme:high contrast", "theme:cobalt ", "theme:#ffffff", "theme:../private", "theme:cobalt:apply", "theme:cobalt\n", "themes.preview:cobalt"} {
		if _, ok := mod.DestinationLabel(mod.DestinationID(invalid)); ok {
			t.Errorf("accepted %q", invalid)
		}
		if _, err := mod.Dashboard("Palette", []mod.Component{{Kind: "navigate", Value: invalid}}); err == nil {
			t.Errorf("accepted manifest %q", invalid)
		}
	}
}
