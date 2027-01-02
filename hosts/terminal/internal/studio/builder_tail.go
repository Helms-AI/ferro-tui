package studio

import "slices"

// History is pinned to the bottom. One additional line preserves the
// overflow marker without laying out turns entirely above the viewport.
type builderTail struct {
	width, height int
	text, good    string
	turns         []designTurn
	rows          []line
}

func (t *builderTail) render(turns []designTurn, width, height int, colors palette) []line {
	if t.width == width && t.height == height && t.text == colors.Text && t.good == colors.Good && slices.Equal(t.turns, turns) {
		return t.rows
	}
	*t = builderTail{width: width, height: height, text: colors.Text, good: colors.Good, turns: slices.Clone(turns)}
	limit := max(1, height+1)
	appendLast := func(text, color string) {
		parts := wrap(text, width)
		for i := len(parts) - 1; i >= 0 && len(t.rows) < limit; i-- {
			t.rows = append(t.rows, line{parts[i], color, false})
		}
	}
	for i := len(turns) - 1; i >= 0 && len(t.rows) < limit; i-- {
		appendLast(turns[i].result, colors.Good)
		if len(t.rows) < limit {
			appendLast("You  "+turns[i].request, colors.Text)
		}
	}
	slices.Reverse(t.rows)
	t.rows = slices.Clip(t.rows)
	return t.rows
}
