package studio

import (
	"errors"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func (w *workspace) verifiedWorkflowSource(name string) (*mod.Entry, error) {
	const missing = "Choose a saved render-only workflow · F9 to browse"
	e, err := w.uniqueModSource(name, missing)
	if err != nil {
		return nil, err
	}
	// Share the Status form checks for path ambiguity, provider support and
	// render-only eligibility, then recheck the registration and file digest.
	if w.bindingEntry(e.ID, e.Path, mod.FormCapabilities().SchemaVersion) != e || !e.Current() {
		return nil, errors.New(missing)
	}
	return e, nil
}
