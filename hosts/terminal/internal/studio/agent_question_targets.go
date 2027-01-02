package studio

import (
	"errors"
	"strings"
)

// questionTargets resolves names before any side conversations are opened.
// Only an implicit audience may skip a busy recipient.
func (w *workspace) questionTargets(names []string) (map[string]bool, error) {
	installed := make(map[string]bool, len(w.agents))
	for _, p := range w.agents {
		switch p.ID {
		case "codex", "claude", "ollama":
			if installed[p.ID] {
				return nil, errors.New("Duplicate agent installation · check Agents")
			}
			installed[p.ID] = true
		}
	}
	selected := make(map[string]bool, len(installed))
	if len(names) == 0 {
		if len(installed) == 0 {
			return nil, errors.New("No installed agents · check PATH or Ollama model")
		}
		for id := range installed {
			if thread := w.parallel.threads[id]; thread == nil || thread.cancel == nil {
				selected[id] = true
			}
		}
		if len(selected) == 0 {
			return nil, errors.New("All agents are working · wait for one to finish")
		}
		return selected, nil
	}
	for _, name := range names {
		id := questionAgentID(strings.TrimSpace(name))
		if !installed[id] {
			return nil, errors.New("Choose an installed agent · Codex, Claude Code or Ollama")
		}
		if selected[id] {
			return nil, errors.New("Choose each agent only once")
		}
		if thread := w.parallel.threads[id]; thread != nil && thread.cancel != nil {
			return nil, errors.New(agentLabel(id) + " is working · wait or choose another agent")
		}
		selected[id] = true
	}
	return selected, nil
}
