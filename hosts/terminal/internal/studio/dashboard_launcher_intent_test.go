package studio

import "testing"

func TestDashboardLauncherRequest(t *testing.T) {
	for _, text := range []string{
		"Build a dashboard launcher", "Create a launcher for my saved dashboards",
		"Please build me a launcher for my saved dashboards.", "  CREATE ME A DASHBOARD LAUNCHER!  ", "Please  create  a  dashboard  launcher.",
	} {
		if !dashboardLauncherRequest(text) || workflowLauncherRequest(text) {
			t.Errorf("missed or shared route for %q", text)
		}
	}
	for _, text := range []string{
		"Build a dashboard launcher and open Daily", "Create a launcher for my saved dashboards. Run it",
		"Build a dashboard launcher in my app", "Build a dashboard launcher\nPublish it", "Create a dashboard\tlauncher",
		"Build a dashboard", "Create a workflow launcher", "Build a dashboard for my saved workflows",
		"Show my saved dashboards", "Open dashboard launcher", "How do I build a dashboard launcher?", "/mod dashboards",
	} {
		if dashboardLauncherRequest(text) {
			t.Errorf("claimed %q", text)
		}
	}
}
