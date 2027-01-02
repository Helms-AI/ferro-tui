package mod

import (
	"strings"

	"golang.org/x/text/unicode/norm"
)

// Compare display labels only when checking for collisions. Keep stored
// spellings, joiners, field lookup and exact sharing rules unchanged.
func fieldLabelsCollide(a, b string) bool {
	key := func(label string) string {
		label = strings.ReplaceAll(label, "\u200b", "")
		return norm.NFC.String(strings.TrimSpace(label))
	}
	return strings.EqualFold(key(a), key(b))
}
