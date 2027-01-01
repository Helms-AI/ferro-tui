package studio

import (
	"fmt"
	"regexp"
)

var agentMonitorRequest = regexp.MustCompile(`(?i)^(?:please +)?(?:build|create) +(?:me +)?(?:a +mod +that +monitors +my +running +agents|an +agent +monitor)(?: +beside +chat)?[.!]?$`)

type requestCounts struct{ active, stopping int }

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
	count := func(stopping bool) {
		if stopping {
			c.stopping++
		} else {
			c.active++
		}
	}
	if ctx := w.chat.ctx; ctx != nil {
		count(ctx.Err() != nil)
	}
	for _, t := range w.parallel.threads {
		if t.cancel != nil {
			count(t.stopped)
		}
	}
	return c
}
