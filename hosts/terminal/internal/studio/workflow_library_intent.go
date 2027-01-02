package studio

import "strings"

func (w *workspace) workflowLibraryRequest(text string) bool {
	text = strings.TrimSpace(text)
	if text == "/mod workflows" {
		return w.modByName("workflows") == nil
	}
	phrase := strings.TrimPrefix(strings.ToLower(text), "please ")
	switch strings.TrimRight(phrase, "?.!") {
	case "show my saved workflows", "list saved workflows", "browse workflows":
		return true
	}
	return false
}
