package studio

import "strings"

const modGuideCommand = "/mod help"

func (w *workspace) modGuideRequest(text string) bool {
	text = strings.TrimSpace(text)
	if text == modGuideCommand {
		return w.modByName("help") == nil
	}
	phrase := strings.TrimPrefix(strings.ToLower(text), "please ")
	switch strings.TrimRight(phrase, "?.!") {
	case "show mod commands", "show me mod commands", "what can i do with mods":
		return true
	}
	return false
}
