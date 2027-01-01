package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"strings"
)

type paneModRef struct {
	name   string
	schema int
	ref    libraryRef
}

func (selector *paneModRef) resolve(w *workspace) (*mod.Entry, string) {
	const missing = "Choose an enabled dashboard or render-only workflow · F9 to browse"
	entry, err := w.uniqueModSource(selector.name, missing)
	if err != nil {
		return nil, err.Error()
	}
	if w.bindingEntry(entry.ID, entry.Path, selector.schema) != entry || !entry.Current() || (selector.ref.id != "" && !selector.ref.matches(entry)) {
		return nil, missing
	}
	selector.ref = libraryRef{entry.Name, entry.ID, entry.Path, entry.Digest}
	return entry, ""
}

func newPaneModRef(name, kind string) *paneModRef {
	schema := mod.FormCapabilities().SchemaVersion
	if strings.EqualFold(kind, "dashboard") {
		schema = mod.DashboardCapabilities().SchemaVersion
	}
	return &paneModRef{name: name, schema: schema}
}
