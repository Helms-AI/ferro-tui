package studio

import (
	"encoding/json"
	"errors"
)

const (
	layoutDocumentVersion  = 1
	layoutDocumentMaxBytes = 64 << 10
)

type layoutDocument struct {
	Version int    `json:"layout_version"`
	Name    string `json:"name"`
	Layout  node   `json:"layout"`
}

func encodeLayoutDocument(name string, layout node) ([]byte, error) {
	if !validLayoutName(name) {
		return nil, errors.New("Choose a valid saved layout name")
	}
	// The saved tree only exposes stable Mod and agent IDs. Pane state is private.
	if err := layout.validate(0); err != nil {
		return nil, err
	}
	for _, pane := range layout.leaves() {
		for _, row := range pane.Items {
			switch row.Action {
			case "":
				continue
			case "check", "test", "build":
				if row.Value != "" {
					return nil, errors.New("Choose a panel action or a note")
				}
			default:
				return nil, errors.New("Layout exports only support check, test and build actions")
			}
		}
	}
	data, err := json.MarshalIndent(layoutDocument{Version: layoutDocumentVersion, Name: name, Layout: layout}, "", "  ")
	if err != nil {
		return nil, errors.New("Could not encode this layout")
	}
	if len(data)+1 > layoutDocumentMaxBytes {
		return nil, errors.New("Shorten the layout to fit 64 KiB")
	}
	return append(data, '\n'), nil
}
