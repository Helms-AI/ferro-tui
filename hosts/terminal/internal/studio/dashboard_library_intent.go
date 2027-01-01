package studio

import "strings"

// Keep a registered Mod reachable by its ID or display name, even when
// that name also serves as the library shortcut.
func (w *workspace) dashboardLibraryRequest(text string) bool {
	if text == "/mod dashboards" {
		return w.modByName("dashboards") == nil
	}
	phrase := strings.TrimPrefix(strings.ToLower(text), "please ")
	switch strings.TrimRight(phrase, "?.!") {
	case "show my dashboards", "list my dashboards", "show saved dashboards":
		return true
	}
	return false
}
