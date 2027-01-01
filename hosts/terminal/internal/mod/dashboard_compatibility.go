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
	const limit = 192
	message := prefix + " · " + issue
	if len(choices) != 0 {
		// Keep every choice and the exact path, even for deeply nested metrics.
		options := strings.Join(choices, ", ")
		if len(message)+len(" · choose ")+len(options) > limit {
			short := strings.Replace(issue, "unknown dashboard ", "unknown ", 1)
			message = prefix + " · " + short + " · " + options
			if len(message) > limit {
				suffix := " " + short + " " + strings.Join(choices, ",")
				if len(prefix)+len(suffix) > limit {
					// Children are the only nested arrays of components.
					prefix = strings.ReplaceAll(prefix, ".children", "")
				}
				message = prefix + suffix
			}
		} else {
			message += " · choose " + options
		}
	}
	return &DashboardCompatibilityError{message: message}
}
