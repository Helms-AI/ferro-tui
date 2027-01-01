package studio

import (
	"strings"

	"github.com/rivo/uniseg"
)

// wrapSavePath preserves the cleaned path verbatim, including spaces and
// repeated separators. Keep the Mod ID and filename together when possible.
func wrapSavePath(path string, cols int) []string {
	cols = max(1, cols)
	suffix := len(path)
	if slash := strings.LastIndexByte(path, '/'); slash >= 0 {
		parent := strings.TrimRight(path[:slash], "/")
		start := strings.LastIndexByte(parent, '/') + 1
		if width(path[start:]) <= cols {
			suffix = start
		}
	}

	var lines []string
	line, used := 0, 0
	place := func(start, cells int) {
		if start > line && used+cells > cols {
			lines = append(lines, path[line:start])
			line, used = start, 0
		}
		used += cells
	}

	// Place whole components before splitting oversized ones at cell boundaries.
	component := func(start, end int) {
		if start == end {
			return
		}
		part := path[start:end]
		if cells := width(part); cells <= cols {
			place(start, cells)
			return
		}
		g := uniseg.NewGraphemes(part)
		for g.Next() {
			offset, _ := g.Positions()
			place(start+offset, g.Width())
		}
	}
	start := 0
	g := uniseg.NewGraphemes(path)
	for start < suffix && g.Next() {
		if strings.HasPrefix(g.Str(), "/") {
			from, to := g.Positions()
			if cells := width(path[start:to]); cells <= cols {
				place(start, cells)
			} else {
				component(start, from)
				place(from, g.Width())
			}
			start = to
		}
	}
	// The separator can carry combining marks from the next name.
	component(start, len(path))
	return append(lines, path[line:])
}
