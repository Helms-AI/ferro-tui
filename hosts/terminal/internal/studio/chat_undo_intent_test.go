package studio

import "testing"

func TestChatMoveUndoIntent(t *testing.T) {
	for _, input := range []string{
		"Undo the last Chat move", "Undo Chat move", "Undo the last pane move",
		" Please undo the last Chat move. ", "PLEASE UNDO CHAT MOVE.", "Please undo the last pane move.",
	} {
		if !isChatMoveUndo(input) {
			t.Errorf("missed %q", input)
		}
	}
	for _, input := range []string{
		"Undo", "/undo", "Undo the last move", "Undo pane move", "Undo the last edit",
		"How do I undo the last Chat move?", "Undo Chat move?", "Undo the last Chat movement",
		"Undo Chat move and save", "Undo the last pane move. Run tests", "Undo Chat move.\nOpen layout Chat",
		"Undo the last Chat move in the mobile app",
	} {
		if isChatMoveUndo(input) {
			t.Errorf("captured %q", input)
		}
	}
}
