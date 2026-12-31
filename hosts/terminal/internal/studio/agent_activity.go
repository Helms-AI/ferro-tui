package studio

import (
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

// Progress snapshots follow the same ordered channel as that turn's reply,
// without adding tool output or status lines to future prompts.
type agentProgress struct {
	phase   agent.Activity
	details agent.Details
}

func observeProvider(req *agent.Request, post func(agentProgress)) {
	snapshot := agentProgress{details: agent.Details{ProviderID: req.Provider.ID}}
	req.OnActivity = func(next agent.Activity) { snapshot.phase = next; post(snapshot) }
	req.OnDetails = func(d agent.Details) { snapshot.details = d; post(snapshot) }
}

func activityLabel(phase agent.Activity, stopped bool) string {
	if stopped {
		return "Stopping"
	}
	switch phase {
	case agent.Reading:
		return "Reading files"
	case agent.Searching:
		return "Searching"
	case agent.UsingTool:
		return "Using a tool"
	case agent.Responding:
		return "Responding"
	default:
		return "Working"
	}
}

func progressLabel(provider string, phase agent.Activity, stopped bool, since time.Time, room int) string {
	label := activityLabel(phase, stopped)
	heading := provider + " · " + label
	full := heading + " · " + time.Since(since).Round(time.Second).String()
	if width(full) <= room {
		return full
	}
	if width(heading) <= room {
		return heading
	}
	return provider
}
