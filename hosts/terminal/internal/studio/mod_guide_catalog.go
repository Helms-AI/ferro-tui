package studio

import "github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"

type modGuideItem struct{ label, detail, request string }

// Natural-language routes keep the guide independent of user-defined /mod aliases.
func (w *workspace) modGuideItems() []modGuideItem {
	items := []modGuideItem{
		{"Dashboard guide", "Explore metrics and actions", "What can dashboard Mods do?"},
		{"Form guide", "Explore fields and examples", "What can form Mods do?"},
		{"Agent monitor", "Preview running requests", "Build an agent monitor"},
		{"Git dashboard", "Preview branch and operation", "Build a Git dashboard"},
		{"Saved boards", "Browse project tasks", "Show project boards"},
		{"Project board", "Track tasks, agents and checks", "Build a project management workspace"},
		{"Project explorer", "Find and open Ferro files", "Build a project explorer"},
		{"Pull request review", "Create a review brief", "Build me a pull request review workflow"},
		{"Import workflow", "Choose a template file", "Import workflow template"},
		{workflowLibrary, "Find a reusable form", "Show my saved workflows"},
		{"Mod health", "Preview readiness counts", "Show Mod health"},
		{pausedModsMenu, "Find problems to fix", "Which Mods are paused?"},
		{"Pane bindings", "Customize built-in panes", "Which panes can I customize?"},
		{linkHealthMenu, "Find dashboards to repair", "Which dashboards have broken links?"},
		{"Workspace launcher", "Customize workspace shortcuts", "Build a workspace launcher"},
	}
	for _, prompt := range workflowSources(w.history) {
		if _, err := mod.PromptWorkflow(prompt); err == nil {
			items = append(items, modGuideItem{"Workflow from Chat", "Choose prompts to reuse", "Turn this chat into a workflow"})
			break
		}
	}
	return items
}
