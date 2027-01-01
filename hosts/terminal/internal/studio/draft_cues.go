package studio

import (
	"maps"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Only the preview receives these substitutions. Keep the actual answers
// and the renderer’s fallback for omitted, nonempty defaults intact.
func draftCues(fields []mod.Field, values map[string]string) map[string]string {
	display := make(map[string]string, len(fields))
	maps.Copy(display, values)
	for _, field := range fields {
		if field.Kind != "text" {
			continue
		}
		if answer, present := values[field.ID]; answer != "" || !present && field.Default != "" {
			continue
		}
		display[field.ID] = "‹" + strings.Map(cueRune, field.Label) + "›"
	}
	return display
}

// Use fullwidth equivalents so labels cannot introduce Markdown or slots.
func cueRune(r rune) rune {
	if strings.ContainsRune("\x60|*_{}[]()<>~\\&", r) {
		return '！' + (r - '!')
	}
	return r
}
