package studio

import (
	"strings"
	"testing"
)

func TestComposerWordPositions(t *testing.T) {
	const body = "go 界界a\nabcdefg\né 👩‍🔬xyz"
	var e editor
	e.set(body)
	for pos := 0; pos <= len(e.runes); pos++ {
		e.pos = pos
		l := e.layout(6)
		var shown []string
		for _, row := range l.rows {
			shown = append(shown, string(e.runes[row.start:row.end]))
		}
		if got := strings.Join(shown, "|"); got != "go |界界a|abcdef|g|é |👩‍🔬xyz" {
			t.Fatalf("word breaks or graphemes changed: %q", got)
		}
		row := l.rows[l.caret]
		if pos < row.start || pos > row.end || pos == row.end && l.caret+1 < len(l.rows) && l.rows[l.caret+1].start == pos {
			t.Fatalf("wrong caret row for %d", pos)
		}
	}
	doc := modDocument{}
	doc.buffer.set("go test")
	if got := doc.view().layout(6).rows[0].end; got != 6 {
		t.Fatal("source editor must retain cell wrapping", got)
	}
}
