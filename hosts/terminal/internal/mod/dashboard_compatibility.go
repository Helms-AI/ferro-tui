package mod

import (
	"strconv"
	"strings"
)

// DashboardCompatibilityError describes unsupported dashboard vocabulary using only host-owned text.
type DashboardCompatibilityError struct{ message string }

func (e *DashboardCompatibilityError) Error() string { return e.message }

// Build the path only on failure. Depth and indices are bounded by walk;
// no labels, provider text or invalid values are retained in the error.
func (d *dashboardSpec) compatibility(depth int, field, issue string, choices []string) error {
	var path strings.Builder
	path.WriteString("view")
	for i, pos := range d.indices[:depth] {
		if i > 0 {
			path.WriteString(".children")
		}
		path.WriteByte('[')
		path.WriteString(strconv.Itoa(pos))
		path.WriteByte(']')
	}
	prefix := path.String() + "." + field
	return &DashboardCompatibilityError{message: compatibilityMessage(prefix, issue, choices)}
}

// Compact the wording before shortening paths. For navigation, link to
// the complete offline contract when listing the targets would hide the path.
func compatibilityMessage(prefix, issue string, choices []string) string {
	const limit = 192
	if len(choices) == 0 {
		return prefix + " · " + issue
	}
	options := strings.Join(choices, ", ")
	if message := prefix + " · " + issue + " · choose " + options; len(message) <= limit {
		return message
	}
	short := strings.Replace(issue, "unknown dashboard ", "unknown ", 1)
	if message := prefix + " · " + short + " · " + options; len(message) <= limit {
		return message
	}
	compact := strings.Join(choices, " ")
	suffix := " " + short + " " + compact
	if len(prefix)+len(suffix) <= limit {
		return prefix + suffix
	}
	if message := prefix + " choose " + compact; len(message) <= limit {
		return message
	}
	if issue == "unknown dashboard destination" {
		return prefix + " · unknown destination · see ferro-tui mod capabilities"
	}
	nested := strings.ReplaceAll(prefix, ".children", "")
	if len(nested)+len(suffix) <= limit {
		return nested + suffix
	}
	return nested + " choose " + compact
}
