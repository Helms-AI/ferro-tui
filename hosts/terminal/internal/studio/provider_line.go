package studio

import (
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"os"
)

// The composer describes the next request. Per-reply summaries carry what
// the provider actually reported, even when settings subsequently change.
func (w *workspace) configuredModel(id string) string {
	model := w.prefs.Models[id]
	if model == "" && id == "ollama" {
		model = os.Getenv("FERRO_TUI_OLLAMA_MODEL")
	}
	if model == "" {
		return "CLI default"
	}
	if !agent.ValidModel(id, model) {
		return "Check model in F5"
	}
	return model
}

func (w *workspace) providerLabel(id string, cols int) string {
	if id == "" || id == "offline" {
		return ""
	}
	name := agentLabel(id)
	model := w.configuredModel(id)
	prefix := name + " · "
	suffix := ""
	if len(effortChoices(id)) > 0 {
		suffix = " · " + w.prefs.effort(id) + " effort"
		if width(prefix+suffix)+min(12, width(model)) > cols {
			suffix = ""
		}
	}
	room := cols - width(prefix+suffix)
	if room < min(8, width(model)) {
		if width(name) <= cols {
			return name
		}
		return ""
	}
	return prefix + fit(model, room) + suffix
}

func (w *workspace) composerInfo(p painter, r rect, id string) rect {
	if r.h > 2 {
		p.line(r, r.h-1, w.providerLabel(id, r.w-4), p.Muted, p.Canvas, false)
		r.h--
	}
	return r
}
