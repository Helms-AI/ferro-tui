package studio

import "testing"

func TestIsProjectExplorerRequest(t *testing.T) {
	for _, text := range []string{
		"Build me a project explorer beside Chat", "Create a project explorer", "Make a project explorer Mod",
		"Please create me a project explorer Mod beside Chat.", "  MAKE A PROJECT EXPLORER!  ", "Build a project explorer",
	} {
		if !isProjectExplorerRequest(text) {
			t.Errorf("missed %q", text)
		}
	}
	for _, text := range []string{
		"Build a project explorer instead of Chat", "Replace Chat with a project explorer", "Make a project explorer Mod to replace Files",
		"Build a project explorer and open a file", "Create a project explorer beside Chat. Run tests", "Create a project explorer with a code view",
		"Create a project explorer in my app", "Make a project explorer\nPublish it", "Build a project\texplorer",
		"Can you make a project explorer?", "Open project explorer", "Create a project", "Build a project dashboard", "Add a link to Project files",
	} {
		if isProjectExplorerRequest(text) {
			t.Errorf("claimed %q", text)
		}
	}
}
