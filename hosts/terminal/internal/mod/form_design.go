package mod

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

// Only the form description crosses the file or provider boundary. A saved
// field's default belongs to the local registration.
type designField struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Kind    string   `json:"kind"`
	Options []string `json:"options,omitempty"`
}

type formDesign struct {
	Title    string        `json:"title"`
	Fields   []designField `json:"fields"`
	Template string        `json:"template"`
	Button   string        `json:"button"`
}

const formDesignDepth = 4

// CanonicalDesignJSON checks the JSON structure shared by form proposals and
// Chat Mod calls. The caller still decodes against the appropriate contract.
func CanonicalDesignJSON(source string) bool {
	return canonicalDesignJSON(source, formDesignDepth)
}

func canonicalDesignJSON(source string, levels int) bool {
	d := json.NewDecoder(strings.NewReader(source))
	if !utf8.ValidString(source) || !uniqueDesign(d, levels) {
		return false
	}
	_, err := d.Token()
	return err == io.EOF
}

// A valid form has only three levels of containers below the root. Reject
// duplicate JSON keys instead of merging an ambiguous proposal.
func uniqueDesign(d *json.Decoder, remaining int) bool {
	if remaining < 0 {
		return false
	}
	t, err := d.Token()
	if err != nil || t == nil {
		return false
	}
	switch t {
	case json.Delim('{'):
		keys := make(map[string]bool)
		for d.More() {
			k, err := d.Token()
			key, ok := k.(string)
			if err != nil || !ok || len(key) != utf8.RuneCountInString(key) || key != strings.ToLower(key) || keys[key] || !uniqueDesign(d, remaining-1) {
				return false
			}
			keys[key] = true
		}
	case json.Delim('['):
		for d.More() {
			if !uniqueDesign(d, remaining-1) {
				return false
			}
		}
	default:
		return true
	}
	_, err = d.Token()
	return err == nil
}

func decodeDesign[T formDesign | workflowTemplatePack](source string, into *T, levels int) bool {
	if len(source) > sourceLimit || !canonicalDesignJSON(source, levels) {
		return false
	}
	dec := json.NewDecoder(strings.NewReader(source))
	dec.DisallowUnknownFields()
	return dec.Decode(into) == nil
}

// DecodeFormDesign validates a provider's proposal without granting it registration metadata.
func DecodeFormDesign(source string) (Manifest, error) {
	var f formDesign
	if !decodeDesign(source, &f, formDesignDepth) {
		return Manifest{}, errInvalidForm
	}
	return f.preview()
}

var errInvalidForm = errors.New("Invalid form · Revise and retry")

func (f formDesign) preview() (Manifest, error) {
	if strings.TrimSpace(f.Title) == "" || len(f.Fields) == 0 {
		return Manifest{}, errInvalidForm
	}
	m := f.manifest()
	if err := Validate(m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func (f formDesign) manifest() Manifest {
	m := Manifest{SchemaVersion: formVersion, ID: "preview", Name: "Preview", Menu: "Mods", Title: f.Title, Template: f.Template, Commands: []Command{{ID: "show", Label: f.Button, Action: formRender}}}
	for _, field := range f.Fields {
		m.Fields = append(m.Fields, Field{ID: field.ID, Label: field.Label, Kind: field.Kind, Options: field.Options})
	}
	return m
}

// EncodeFormDesign excludes saved defaults and local registration details.
func EncodeFormDesign(current Manifest) (string, error) {
	if !renderOnlyForm(current) || Validate(current) != nil {
		return "", errors.New("Choose a valid render-only draft")
	}
	source, err := json.Marshal(portableForm(current))
	if err != nil || len(source) > sourceLimit {
		return "", errors.New("Draft exceeds the 16 KiB design limit")
	}
	return string(source), nil
}

func portableForm(current Manifest) formDesign {
	form := formDesign{Title: current.Title, Template: current.Template, Button: current.Commands[0].Label}
	for _, field := range current.Fields {
		form.Fields = append(form.Fields, designField{
			ID: field.ID, Label: field.Label, Kind: field.Kind, Options: field.Options,
		})
	}
	return form
}
