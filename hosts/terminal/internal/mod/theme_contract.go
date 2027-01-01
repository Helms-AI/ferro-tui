package mod

import (
	"encoding/json"
	"slices"
	"sync"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/hostspec"
)

type ThemeID string
type ThemeDescriptor struct {
	ID   ThemeID `json:"id"`
	Name string  `json:"name"`
}

type ThemeContract struct {
	Version int               `json:"version"`
	Themes  []ThemeDescriptor `json:"themes"`
}

type paletteManifest struct {
	Schema int               `json:"schema_version"`
	Themes []ThemeDescriptor `json:"themes"`
}

// Read the same generated manifest as the renderer, without exporting
// color values or consulting the user's preferences.
var builtInThemes = sync.OnceValue(func() []ThemeDescriptor {
	var m paletteManifest
	if json.Unmarshal(hostspec.Workspace(), &m) != nil || m.Schema != 1 || len(m.Themes) == 0 {
		panic("invalid embedded palette catalog")
	}
	seen := make(map[ThemeID]bool, len(m.Themes))
	for _, theme := range m.Themes {
		if !validID.MatchString(string(theme.ID)) || !label(theme.Name) || seen[theme.ID] {
			panic("invalid embedded theme")
		}
		seen[theme.ID] = true
	}
	return m.Themes
})

// ThemeCapabilities lists the host palettes in preview order.
func ThemeCapabilities() ThemeContract {
	return ThemeContract{Version: 1, Themes: slices.Clone(builtInThemes())}
}

// ThemeTarget resolves an exact built-in ID. A dashboard cannot supply
// theme tokens, paths, or instructions to persist a choice.
func ThemeTarget(dest DestinationID) (ThemeDescriptor, bool) {
	id, ok := localTarget(dest, "theme:")
	if ok {
		for _, theme := range builtInThemes() {
			if theme.ID == ThemeID(id) {
				return theme, true
			}
		}
	}
	return ThemeDescriptor{}, false
}
