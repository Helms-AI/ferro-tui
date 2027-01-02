package studio

import "testing"

func TestIsProjectBoardRequest(t *testing.T) {
	for _, text := range []string{
		"Build a project management workspace", "Create a project board", "Build me a project dashboard", "Make a project management Mod",
		"Please make me a project management dashboard beside Chat.", "  CREATE A PROJECT MANAGEMENT BOARD!  ", "Please  build a project board beside Chat",
	} {
		if !isProjectBoardRequest(text) {
			t.Errorf("missed %q", text)
		}
	}
	for _, text := range []string{
		"Create a project", "Create a project workspace", "Build a project Mod", "Build a Mod for a project dashboard", "Build a dashboard",
		"Build me a project dashboard with build status. Put it under Development.", "Create a project board and run tests",
		"Build a project board in my app", "Make a project management Mod then publish", "Create a project board beside Chat. Send it",
		"Build a project\tboard", "Create a project board\nOpen it", "How do I create a project board?", "Open a project board",
		"Create a project named Board", "Build a Git dashboard", "Add a project board as a tab", "/project",
	} {
		if isProjectBoardRequest(text) {
			t.Errorf("claimed %q", text)
		}
	}
}
