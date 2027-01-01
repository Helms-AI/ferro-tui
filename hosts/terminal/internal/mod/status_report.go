package mod

import (
	_ "embed"
	"errors"
	"sync"
)

//go:embed status_report.json
var statusReportSource string

var bundledReport = sync.OnceValues(func() (Manifest, error) {
	return statusReportPreview(statusReportSource)
})

// StatusReportTemplate returns an independent render-only draft for the wizard and Chat.
func StatusReportTemplate() (Manifest, error) {
	m, err := bundledReport()
	if err != nil {
		return Manifest{}, err
	}
	return copyPreview(m), nil
}

func statusReportPreview(src string) (Manifest, error) {
	m, err := parseManifest(src)
	if err != nil || !renderOnlyForm(m) {
		return Manifest{}, errors.New("Status report unavailable")
	}
	preview := formDesignPreview(m, m)
	var draft Draft
	if err := draft.Push(preview); err != nil {
		return Manifest{}, errors.New("Status report cannot fit in a preview")
	}
	return preview, nil
}
