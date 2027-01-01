package studio

import (
	"errors"
	"regexp"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var fieldMoveStart = regexp.MustCompile(`(?i)^(?:please\s+)?move\s+(?:(this)\s+)?field\b`)
var fieldMoveEnd = regexp.MustCompile(`(?i) +(?:to +(?:the +)?)?(first|last|up|down)\.?$`)
var errFieldMove = errors.New("Try “Move field Owner first” or “Move this field up”")

func (b *modBuilder) editFormField(text string) (bool, error) {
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
		f := b.preview.form
		if f == nil || f.chosen < 0 || f.chosen >= len(b.preview.entry.Fields) {
			return true, errors.New("Select a form field in the preview first")
		}
		label = b.preview.entry.Fields[f.chosen].Label
	}
	if rename {
		return true, b.history.RenameField(label, next)
	}
	return true, b.history.MoveField(label, position)
}
