package studio

import (
	"path/filepath"
	"strconv"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Summarize the catalog snapshot without parsing source or exposing decoder errors.
func pausedModRow(e mod.Entry) (label, detail string, paused bool) {
	if e.Disabled {
		return "", "", false
	}
	detail = "Mod paused"
	if e.Problem == "" {
		var failed int
		var provider string
		for _, binding := range e.Bindings {
			if binding.Problem != "" {
				failed++
				provider = binding.Provider
			}
		}
		switch failed {
		case 0:
			return "", "", false
		case 1:
			detail = "Provider paused"
			switch provider {
			case "codex", "claude", "ollama":
				detail = agentLabel(provider) + " paused"
			}
		default:
			detail = strconv.Itoa(failed) + " providers paused"
		}
	}
	label = e.Name
	if label == "" {
		label = filepath.Base(e.Path)
		if label == "mod.json" {
			parent := filepath.Base(filepath.Dir(e.Path))
			if parent != "." && parent != "/" {
				label = filepath.Join(parent, label)
			}
		}
	}
	return clean(label), detail, true
}
