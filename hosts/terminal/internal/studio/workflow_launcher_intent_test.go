package studio

import "testing"

func TestWorkflowLauncherRequest(t *testing.T) {
	for _, text := range []string{
		"Build a workflow dashboard", "Build a dashboard for my saved workflows", "Create a workflow launcher",
		" Please build me a workflow dashboard. ", "CREATE ME A DASHBOARD FOR MY SAVED WORKFLOWS!",
		"Please  create  a  workflow  launcher.", "Build me a workflow launcher",
	} {
		if !workflowLauncherRequest(text) {
			t.Errorf("missed %q", text)
		}
	}
	for _, text := range []string{
		"Build a workflow dashboard and open Daily", "Please create a workflow launcher then run it", "Build a dashboard for my saved workflows. Save it",
		"Create a workflow launcher in my app", "Build a workflow dashboard\nRun tests", "Build a workflow\ndashboard", "Create a workflow\tlauncher", "Build a workflow\u202edashboard",
		"Create a workflow from this chat", "Show my saved workflows", "Build a dashboard", "How do I create a workflow launcher?", "/mod workflows",
	} {
		if workflowLauncherRequest(text) {
			t.Errorf("claimed %q", text)
		}
	}
}
