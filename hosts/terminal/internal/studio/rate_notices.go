package studio

import (
	"slices"
	"strings"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

type reportedWindow struct {
	limit agent.RateLimit
	at    time.Time
}
type rateWindows map[string][]reportedWindow

func (windows *rateWindows) observe(d agent.Details, now time.Time) {
	if len(d.RateLimits) == 0 || d.ProviderID == "" {
		return
	}
	if *windows == nil {
		*windows = make(rateWindows)
	}
	rows := (*windows)[d.ProviderID]
	for _, limit := range d.RateLimits {
		entry := reportedWindow{limit, now}
		if !limit.ObservedAt.IsZero() {
			entry.at = limit.ObservedAt
		}
		i := slices.IndexFunc(rows, func(r reportedWindow) bool { return r.limit.Type == limit.Type })
		if i >= 0 {
			if entry.at.After(rows[i].at) {
				rows[i] = entry
			}
		} else {
			if len(rows) >= 32 {
				rows = slices.Delete(rows, 0, 1)
			}
			rows = append(rows, entry)
		}
	}
	(*windows)[d.ProviderID] = rows
}

func activeWarning(window reportedWindow, now time.Time) string {
	l := window.limit
	if l.ResetsAt != nil && *l.ResetsAt <= now.Unix() || l.ResetsAt == nil && now.Sub(window.at) >= time.Hour {
		return ""
	}
	switch strings.ToLower(l.Status) {
	case "allowed_warning", "warning":
		return "Near limit"
	case "limited", "rate_limited", "rejected", "blocked", "throttled":
		return "Rate limited"
	}
	return ""
}

func (w *workspace) rateHint(p painter, r rect, id string) rect {
	if id == "" || r.h < 3 {
		return r
	}
	now := time.Now()
	main, side := w.inspector.limits[id], w.parallel.limits[id]
	var shown reportedWindow
	var label string
	for _, group := range [][]reportedWindow{main, side} {
		for _, candidate := range group {
			message := activeWarning(candidate, now)
			if message == "" {
				continue
			}
			newer := func(row reportedWindow) bool {
				return row.limit.Type == candidate.limit.Type && row.at.After(candidate.at)
			}
			if slices.ContainsFunc(main, newer) || slices.ContainsFunc(side, newer) {
				continue
			}
			if label == "Rate limited" && message != "Rate limited" || label == message && !candidate.at.After(shown.at) {
				continue
			}
			shown, label = candidate, message
		}
	}
	if label == "" {
		return r
	}
	var suffix string
	if at := shown.limit.ResetsAt; at != nil {
		reset := time.Unix(*at, 0)
		pattern := "15:04"
		if reset.YearDay() != now.YearDay() || reset.Year() != now.Year() {
			pattern = "2 Jan 15:04"
		}
		suffix = " · resets " + reset.Format(pattern)
	}
	window := " · " + reportLabel(shown.limit.Type)
	seen := " · seen " + shown.at.Format("15:04")
	for _, msg := range []string{label + window + suffix + seen, label + window + suffix, label + suffix, label} {
		if width(msg) <= r.w-4 {
			p.line(r, r.h-1, msg, p.Warning, p.Canvas, true)
			r.h--
			break
		}
	}
	return r
}
