package mod

import "errors"

// ReadTemplateDocument loads at most 64 KiB of local template data for
// validation by the host, without exposing file names in errors.
func ReadTemplateDocument(path string) (TemplateDocument, error) {
	raw, err := readSourceLimit(path, 64<<10)
	if err != nil {
		return nil, errors.New("Choose a readable template file up to 64 KiB")
	}
	return raw, nil
}
