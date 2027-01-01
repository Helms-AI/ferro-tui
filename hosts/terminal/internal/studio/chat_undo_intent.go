package studio

import "strings"

func isChatMoveUndo(text string) bool {
	phrase := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(text)), "please ")
	switch strings.TrimSuffix(phrase, ".") {
	case "undo the last chat move", "undo chat move", "undo the last pane move":
		return true
	}
	return false
}
