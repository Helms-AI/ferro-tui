package studio

import (
	"strings"

	"github.com/rivo/uniseg"
)

func taskRowLabel(title string, cols int) string {
	label := fit(title, cols)
	if cols < 2 || label == title || !strings.HasSuffix(label, "…") {
		return label
	}
	// When the final grapheme exceeds the usual suffix budget,
	// shorten the prefix to keep that grapheme visible.
	g := uniseg.NewGraphemes(title)
	var last string
	for g.Next() {
		last = g.Str()
	}
	room := cols - 1 - width(last)
	if room < 0 || strings.HasSuffix(label, last) {
		return label
	}
	g.Reset()
	cut := 0
	for g.Next() {
		room -= g.Width()
		if room < 0 {
			break
		}
		_, cut = g.Positions()
	}
	return title[:cut] + "…" + last
}
