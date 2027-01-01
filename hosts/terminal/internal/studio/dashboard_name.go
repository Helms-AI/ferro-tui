package studio

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Match strings.EqualFold even for characters with more than two case forms.
func dashboardNameKey(name string) string {
	return strings.Map(func(r rune) rune {
		for {
			next := unicode.SimpleFold(r)
			if next <= r {
				return next
			}
			r = next
		}
	}, name)
}

func suggestedDashboardName(base string, entries []mod.Entry) string {
	// Index both namespaces once, including disabled and paused registrations.
	taken := make(map[string]bool, 2*len(entries))
	for i := range entries {
		taken[dashboardNameKey(entries[i].ID)] = true
		taken[dashboardNameKey(entries[i].Name)] = true
	}
	available := func(name string) bool {
		return !taken[dashboardNameKey(name)] && !taken[dashboardNameKey(modID(name))]
	}
	base = strings.TrimSpace(strings.ToValidUTF8(base, ""))
	if len(base) > 64 {
		base = strings.TrimSpace(strings.ToValidUTF8(base[:64], ""))
	}
	if base == "" {
		base = "Dashboard"
	}
	if available(base) {
		return base
	}
	for n := 2; ; n++ {
		suffix := " " + strconv.Itoa(n)
		// Reserve the number in both the display name and the generated ID.
		for len(base)+len(suffix) > 64 || len(modID(base))+len(suffix) > 48 {
			_, size := utf8.DecodeLastRuneInString(base)
			base = strings.TrimSpace(base[:len(base)-size])
		}
		if name := base + suffix; available(name) {
			return name
		}
	}
}
