package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Use the catalog's render-only forms without assigning a saved Mod identity.
func starterFormDraft(title string) (mod.Manifest, error) {
	return namedFormDraft(title, title)
}

func namedFormDraft(starter, title string) (mod.Manifest, error) {
	return mod.StarterDraft(starter, title)
}
