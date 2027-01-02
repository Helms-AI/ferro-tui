package studio

import "testing"

func TestLinkHealthRequest(t *testing.T) {
	for _, text := range []string{
		"Which dashboards have broken links?", "Show dashboards with missing links", "Check dashboard links",
		"  Please check dashboard links. ", "SHOW DASHBOARDS WITH BROKEN LINKS", "Which dashboards have missing links?",
		"Show broken dashboard links", "Please show missing dashboard links.",
	} {
		if !linkHealthRequest(text) {
			t.Errorf("missed %q", text)
		}
	}
	for _, text := range []string{
		"Check dashboard links and repair them", "Check dashboard links in my app", "Show dashboards with missing links then replace them",
		"Which dashboards have broken links? Fix them", "Check dashboard\nlinks", "Check dashboard links.go",
		"How do I check dashboard links?", "Ask agents: Check dashboard links", "Check dashboard Pulse",
		"Replace dashboard link old with new", "Show my dashboards", "Show broken Mods", "Check links", "/mod dashboards",
	} {
		if linkHealthRequest(text) {
			t.Errorf("claimed %q", text)
		}
	}
}
