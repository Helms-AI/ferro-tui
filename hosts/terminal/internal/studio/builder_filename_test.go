package studio

import "testing"

func TestBuilderLeavesSourceFilenamesInChat(t *testing.T) {
	w, _ := templatePreviewFixture(t)
	for _, text := range []string{"Build me a mod.go file", "Design me a plugin.swift file", "Create a dashboard.tsx component"} {
		if w.localDashboardRequest(text) || w.modChat(text) {
			t.Errorf("captured filename %q", text)
		}
	}
}
