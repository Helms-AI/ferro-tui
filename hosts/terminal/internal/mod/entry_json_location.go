package mod

import "errors"

// JSONLocation diagnoses the captured source of a paused, editable Mod.
// Its Manifest may still describe a previous working revision.
func (e Entry) JSONLocation() *JSONLocationError {
	if e.CLI || e.Digest == "" || e.Problem == "" {
		return nil
	}
	_, err := parseManifest(e.Source)
	var location *JSONLocationError
	errors.As(err, &location)
	return location
}
