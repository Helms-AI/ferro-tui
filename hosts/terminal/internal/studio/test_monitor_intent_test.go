package studio

import "testing"

func TestIsTestMonitorRequest(t *testing.T) {
	for _, text := range []string{
		"Build a test monitor", "Add a panel showing failing tests", "Create a test dashboard beside Chat",
		"Please build me a test monitor beside Chat.", "  CREATE ME A TEST DASHBOARD!  ", "Please  add a panel showing failing tests beside Chat.",
	} {
		if !isTestMonitorRequest(text) {
			t.Errorf("missed %q", text)
		}
	}
	for _, text := range []string{
		"Run failing tests", "Create a test dashboard that automatically runs tests", "Build a test monitor and run tests",
		"Add a panel showing failing tests then fix them", "Create a test dashboard beside Chat. Publish it",
		"Build a test monitor\nRun tests", "Build a test\tmonitor", "Create a test dashboard in the web app",
		"How can I build a test monitor?", "Add a test button", "Show failing tests", "Build an agent monitor", "/test",
	} {
		if isTestMonitorRequest(text) {
			t.Errorf("claimed %q", text)
		}
	}
}
