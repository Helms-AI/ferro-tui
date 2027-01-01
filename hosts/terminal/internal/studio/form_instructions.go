package studio

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// The wizard and builder share one form vocabulary. The host supplies
// schema and command metadata after validating the proposed design.
func formDesignInstructions(c mod.FormContract) string {
	var options, choices string
	if slices.Contains(c.FieldKinds, "select") {
		choices = fmt.Sprintf("For select fields only, include an options array of 1 to %d distinct nonempty strings, each up to 80 bytes.\n", c.MaxOptions)
		if c.FieldKinds[0] == "select" {
			options = `,"options":["Ada"]`
		}
	}
	return fmt.Sprintf(`Design a declarative form for Ferro TUI. Only use the description below. Do not access files, tools, programs, or the network. Return one JSON object without fences or commentary. Use exactly these properties:
{"title":"Summary","fields":[{"id":"name","label":"Name","kind":%q%s}],"template":"## Hello {name}","button":"Show result"}
Form schema %d applies. Keep the whole design under 16 KiB. Use nonempty titles, labels and button text up to 80 bytes each.
Use 1 to %d fields. Give each field a unique ID of up to 48 characters starting with a lowercase ASCII letter. Use lowercase ASCII letters, digits, hyphens and underscores. Allowed kinds are %s.
%sReference field IDs in a Markdown template using {id}. Limit the template to %d bytes.
The host supplies the %s action. Omit schema_version, commands and field defaults. Never specify actions, paths, permissions or programs.

Description
`, c.FieldKinds[0], options, c.SchemaVersion, c.MaxFields, strings.Join(c.FieldKinds, ", "), choices, c.MaxTemplateBytes, c.RenderAction)
}
