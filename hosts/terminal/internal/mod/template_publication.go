package mod

import (
	"encoding/json"
	"errors"
)

// TemplateDocument holds reviewed JSON from a host-owned template encoder.
type TemplateDocument []byte

// Create publishes to an already resolved destination without replacing any file.
func (d TemplateDocument) Create(path string) error {
	resolved, err := TemplateExportPath(path)
	if err != nil || resolved != path || !json.Valid(d) {
		return errors.New("Review the document and destination again")
	}
	return publishTemplate(path, d)
}
