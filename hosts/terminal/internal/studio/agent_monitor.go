package studio

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

var agentMonitorRequest = regexp.MustCompile(`(?i)^(?:please +)?(?:build|create) +(?:me +)?(?:a +mod +that +monitors +my +running +agents|an +agent +monitor)(?: +beside +chat)?[.!]?$`)

type requestCounts struct {
	active, stopping                           int
	reading, searching, usingTools, responding int
}

func (c requestCounts) label() string {
	switch {
	case c.active > 0 && c.stopping > 0:
		return fmt.Sprintf("%d active · %d stopping", c.active, c.stopping)
	case c.active > 0:
		return fmt.Sprintf("%d active", c.active)
	case c.stopping > 0:
		return fmt.Sprintf("%d stopping", c.stopping)
	default:
		return "Idle"
	}
}

// Only aggregate the current workspace's primary Chat and side requests.
// Layout previews carry counts, never live contexts, messages or threads.
func (w *workspace) requestCounts() requestCounts {
	c := w.previewCounts
	count := func(phase agent.Activity, stopping bool) {
		if stopping {
			c.stopping++
			return
		}
		c.active++
		switch phase {
		case agent.Reading:
			c.reading++
		case agent.Searching:
			c.searching++
		case agent.UsingTool:
			c.usingTools++
		case agent.Responding:
			c.responding++
		}
	}
	if ctx := w.chat.ctx; ctx != nil {
		count(w.activity, ctx.Err() != nil)
	}
	for _, t := range w.parallel.threads {
		if t.cancel != nil {
			count(t.activity, t.stopped)
		}
	}
	return c
}

func (c requestCounts) activityLabel() string {
	var label strings.Builder
	add := func(count int, phase string) {
		if count <= 0 {
			return
		}
		if label.Len() > 0 {
			label.WriteString(" · ")
		}
		fmt.Fprintf(&label, "%d %s", count, phase)
	}
	add(c.reading, "reading")
	add(c.searching, "searching")
	add(c.usingTools, "using tools")
	add(c.responding, "responding")
	// Include unrecognized activity in the generic working phase.
	add(c.active-c.reading-c.searching-c.usingTools-c.responding, "working")
	add(c.stopping, "stopping")
	if label.Len() == 0 {
		return "Idle"
	}
	return label.String()
}
