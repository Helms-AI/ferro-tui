package studio

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func drawWorkflowReaderTest(t *testing.T, reader *workflowReader, cols, height int, marked bool) []string {
	t.Helper()
	screen := composerScreen(t, cols, height)
	reader.draw(painter{screen, defaults().palette(), cols, height}, rect{0, 0, cols, height}, marked)
	screen.Show()
	return strings.Split(screenText(screen), "\n")
}

func TestWorkflowReaderPlainPrompt(t *testing.T) {
	const source = "**literal** [x] # title\n\ne\u0301 東京 👩‍💻\n\nend"
	reader := &workflowReader{source: source}
	rows := drawWorkflowReaderTest(t, reader, 36, 7, false)
	if !strings.Contains(rows[0], "Your prompt") || !strings.Contains(rows[0], "Not marked") || !strings.Contains(rows[1], "**literal** [x] # title") || strings.TrimSpace(rows[2]) != "" || strings.TrimSpace(rows[4]) != "" || !strings.Contains(rows[5], "end") {
		t.Fatal(rows)
	}
	screen := composerScreen(t, 36, 7)
	reader.draw(painter{screen, defaults().palette(), 36, 7}, rect{0, 0, 36, 7}, true)
	screen.Show()
	if !strings.Contains(screenText(screen), "Marked") || reader.source != source {
		t.Fatal("mark or source changed", screenText(screen))
	}
	ch, marks, _, _ := screen.GetContent(2, 3)
	if ch != 'e' || string(marks) != "\u0301" {
		t.Fatal("combining marks lost")
	}
	ch, marks, _, _ = screen.GetContent(9, 3)
	if string(ch)+string(marks) != "👩‍💻" {
		t.Fatal("emoji split", ch, marks)
	}
}

func TestWorkflowReaderMovement(t *testing.T) {
	r := &workflowReader{source: "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine"}
	for _, step := range []struct {
		key tcell.Key
		top string
	}{
		{tcell.KeyUp, "one"}, {tcell.KeyDown, "two"}, {tcell.KeyPgDn, "five"}, {tcell.KeyEnd, "six"}, {tcell.KeyDown, "six"}, {tcell.KeyUp, "five"}, {tcell.KeyPgUp, "two"}, {tcell.KeyHome, "one"},
	} {
		r.move(step.key)
		rows := drawWorkflowReaderTest(t, r, 36, 5, false)
		if !strings.Contains(rows[1], step.top) || !strings.Contains(strings.Join(rows, ""), "┃") {
			t.Fatalf("%v: %v", step.key, rows)
		}
	}
}

func TestWorkflowReaderReflow(t *testing.T) {
	r := &workflowReader{source: "intro\n\n" + strings.Repeat("abcdefghij", 3) + "TARGET" + strings.Repeat("1234567890", 15)}
	drawWorkflowReaderTest(t, r, 34, 5, false)
	for range 3 {
		r.move(tcell.KeyDown)
	}
	for _, cols := range []int{34, 58, 34, 24, 34} {
		rows := drawWorkflowReaderTest(t, r, cols, 5, false)
		if !strings.Contains(rows[1], "TARGET") {
			t.Fatalf("lost passage at %d: %v", cols, rows)
		}
	}
}
