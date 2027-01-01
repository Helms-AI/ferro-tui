package mod

import (
	_ "embed"
	"errors"
	"sync"
)

//go:embed status_report.json
var statusReportSource string

var bundledReport = bundledForm("Status report", statusReportSource)

// StatusReportTemplate returns an independent render-only draft for the wizard and Chat.
func StatusReportTemplate() (Manifest, error) {
	return bundledReport()
}

// Validate each embedded design once and copy all mutable fields for each draft.
func bundledForm(title, src string) func() (Manifest, error) {
	load := sync.OnceValues(func() (Manifest, error) { return bundledFormPreview(title, src) })
	return func() (Manifest, error) {
		m, err := load()
		if err != nil {
			return Manifest{}, err
		}
		return copyPreview(m), nil
	}
}

func bundledFormPreview(title, src string) (Manifest, error) {
	m, err := parseManifest(src)
	if err != nil || !renderOnlyForm(m) {
		return Manifest{}, errors.New(title + " unavailable")
	}
	preview := formDesignPreview(m, m)
	var draft Draft
	if err := draft.Push(preview); err != nil {
		return Manifest{}, errors.New(title + " cannot fit in a preview")
	}
	return preview, nil
}
