package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var fieldRemovalStart = regexp.MustCompile(`(?i)^(?:please\s+)?remove\s+field\b`)
var selectedRemovalStart = regexp.MustCompile(`(?i)^(?:please\s+)?remove\s+this\s+field\b`)
var currentFieldRemoval = regexp.MustCompile(`(?i)^(?:please +)?remove +this +field\.?$`)
var fieldMoveStart = regexp.MustCompile(`(?i)^(?:please\s+)?move\s+(?:(this)\s+)?field\b`)
var fieldMoveEnd = regexp.MustCompile(`(?i) +(?:to +(?:the +)?)?(first|last|up|down)\.?$`)
var errFieldMove = errors.New("Try “Move field Owner first” or “Move this field up”")

func (b *modBuilder) editFormField(text string) (bool, error) {
	if name, options, matched, err := requestedChoiceEdit(text); matched {
		if err != nil {
			return true, err
		}
		if strings.EqualFold(name, "this field") {
			name, err = b.selectedFieldLabel()
			if err != nil {
				return true, err
			}
		}
		return true, b.history.ChangeChoices(name, options)
	}
	raw := strings.TrimSpace(text)
	if selectedRemovalStart.MatchString(raw) {
		if !currentFieldRemoval.MatchString(raw) {
			return true, errors.New("Try “Remove this field”")
		}
		label, err := b.selectedFieldLabel()
		if err != nil {
			return true, err
		}
		return true, b.history.RemoveField(label)
	}
	if label, matched, err := requestedNamedRemoval(raw, fieldRemovalStart, "Try “Remove field Owner” or “Remove this field”"); matched {
		if err != nil {
			return true, err
		}
		return true, b.history.RemoveField(label)
	}
	label, next, rename, err := requestedComponentRename(text, fieldRenameStart, errFieldRename)
	var position mod.FieldPosition
	if !rename {
		var matched bool
		label, position, matched, err = requestedMove[mod.FieldPosition](text, fieldMoveStart, fieldMoveEnd, errFieldMove)
		if !matched {
			return false, nil
		}
	}
	if err != nil {
		return true, err
	}
	if label == "" {
		label, err = b.selectedFieldLabel()
		if err != nil {
			return true, err
		}
	}
	if rename {
		return true, b.history.RenameField(label, next)
	}
	return true, b.history.MoveField(label, position)
}

func (b *modBuilder) selectedFieldLabel() (string, error) {
	f := b.preview.form
	if f == nil || f.chosen < 0 || f.chosen >= len(b.preview.entry.Fields) {
		return "", errors.New("Select a form field in the preview first")
	}
	return b.preview.entry.Fields[f.chosen].Label, nil
}
