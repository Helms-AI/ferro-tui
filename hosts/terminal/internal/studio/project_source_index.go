package studio

// Prefer an existing pin for this exact file without disturbing any other pin.
func projectSourceIndex(leaves []*node, file string) int {
	fallback := -1
	for i, n := range leaves {
		if n == nil || n.Pane != "source" {
			continue
		}
		if n.state == nil || n.state.pinned == "" {
			if fallback < 0 {
				fallback = i
			}
		} else if n.state.pinned == file {
			return i
		}
	}
	return fallback
}
