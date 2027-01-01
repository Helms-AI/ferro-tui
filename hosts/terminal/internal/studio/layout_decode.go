package studio

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

func decodeLayoutDocument(raw []byte) (layoutDocument, error) {
	invalid := errors.New("Choose a valid Ferro layout document")
	if len(raw) > layoutDocumentMaxBytes {
		return layoutDocument{}, errors.New("Choose a layout file up to 64 KiB")
	}
	// The envelope, seven levels of panes, the items array and a panel row.
	const levels = 1 + 7 + 2
	if !utf8.Valid(raw) || !layoutJSONValue(json.NewDecoder(bytes.NewReader(raw)), levels) {
		return layoutDocument{}, invalid
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	var doc layoutDocument
	if d.Decode(&doc) != nil {
		return layoutDocument{}, invalid
	}
	if _, err := d.Token(); err != io.EOF {
		return layoutDocument{}, invalid
	}
	if doc.Version != layoutDocumentVersion {
		return layoutDocument{}, errors.New("Choose a version 1 layout document")
	}
	// Apply the same structure, action and encoded size limits in both directions.
	if _, err := encodeLayoutDocument(doc.Name, doc.Layout); err != nil {
		return layoutDocument{}, err
	}
	return doc, nil
}

// encoding/json otherwise silently folds case, merges duplicate keys and
// accepts null for strings. Check all levels before building the pane tree.
func layoutJSONValue(d *json.Decoder, remaining int) bool {
	t, err := d.Token()
	if err != nil || t == nil {
		return false
	}
	delim, container := t.(json.Delim)
	if !container {
		return true
	}
	if remaining == 0 {
		return false
	}
	var seen map[string]bool
	if delim == '{' {
		seen = make(map[string]bool)
	}
	for d.More() {
		if seen != nil {
			token, err := d.Token()
			key, ok := token.(string)
			if err != nil || !ok || seen[key] || len(key) != utf8.RuneCountInString(key) || key != strings.ToLower(key) {
				return false
			}
			seen[key] = true
		}
		if !layoutJSONValue(d, remaining-1) {
			return false
		}
	}
	_, err = d.Token()
	return err == nil
}
