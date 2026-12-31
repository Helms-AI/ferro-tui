package agent

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
)

// Details is a sanitized snapshot for one invocation. A missing numeric value
// means the provider did not report it, distinct from a reported zero.
type Details struct {
	ProviderID, Model, Version          string
	PermissionMode, Effort, ServiceTier string
	Tools                               []string
	ToolCalls                           int

	InputTokens, OutputTokens, ReasoningTokens *int64
	CachedTokens, CacheWriteTokens             *int64
	ContextLimit, MaxOutputTokens              *int64
	Turns, DurationMS, APIDurationMS           *int64
	CostUSD                                    *float64

	Architecture, Parameters, Quantization string
	EmbeddingLength                        *int64

	Models     []ModelUsage
	RateLimits []RateLimit
}

// DetailsObserver consumes read-only snapshots in order on the stream goroutine.
type DetailsObserver func(Details)

// Keep metadata separate from the answer decoder. A provider adding a
// new usage shape must not make an otherwise valid answer unreadable.
type tokenReport struct {
	Input     *int64 `json:"input_tokens"`
	Output    *int64 `json:"output_tokens"`
	Cached    *int64 `json:"cached_input_tokens"`
	Read      *int64 `json:"cache_read_input_tokens"`
	Write     *int64 `json:"cache_creation_input_tokens"`
	Reasoning *int64 `json:"reasoning_output_tokens"`
	Tier      string `json:"service_tier"`
}

type modelReport struct {
	Context   *int64   `json:"contextWindow"`
	MaxOutput *int64   `json:"maxOutputTokens"`
	Input     *int64   `json:"inputTokens"`
	Output    *int64   `json:"outputTokens"`
	Cached    *int64   `json:"cacheReadInputTokens"`
	Write     *int64   `json:"cacheCreationInputTokens"`
	Searches  *int64   `json:"webSearchRequests"`
	Cost      *float64 `json:"costUSD"`
}

type limitReport struct {
	Type            string   `json:"rateLimitType"`
	Status          string   `json:"status"`
	OverageStatus   string   `json:"overageStatus"`
	ResetsAt        *int64   `json:"resetsAt"`
	OverageResetsAt *int64   `json:"overageResetsAt"`
	UsingOverage    *bool    `json:"isUsingOverage"`
	Utilization     *float64 `json:"utilization"`
}

type detailsReport struct {
	Model      string                 `json:"model"`
	Version    string                 `json:"claude_code_version"`
	Permission string                 `json:"permissionMode"`
	Effort     string                 `json:"effort"`
	Tools      []string               `json:"tools"`
	Usage      tokenReport            `json:"usage"`
	RateLimit  *limitReport           `json:"rate_limit_info"`
	Models     map[string]modelReport `json:"modelUsage"`
	Turns      *int64                 `json:"num_turns"`
	Duration   *int64                 `json:"duration_ms"`
	API        *int64                 `json:"duration_api_ms"`
	Cost       *float64               `json:"total_cost_usd"`
}

var (
	reportedModel     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,159}(\[1m\])?$`)
	reportedLabel     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)
	privateIdentifier = regexp.MustCompile(`(?i)^(sk-|gh[pousr]_|github_pat_|xox[baprs]-|[0-9a-f]{32,}$|[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$)`)
)

func reportable(pattern *regexp.Regexp, label string) bool {
	return pattern.MatchString(label) && !privateIdentifier.MatchString(label)
}

func metric[T int64 | float64](dest **T, source *T) {
	if source != nil && *source >= 0 {
		*dest = source
	}
}

func (s *activityStream) publish() {
	if s.onDetails == nil {
		return
	}
	details := s.details
	details.Tools = slices.Clone(details.Tools)
	details.Models = slices.Clone(details.Models)
	details.RateLimits = slices.Clone(details.RateLimits)
	s.onDetails(details)
}

func (s *activityStream) readDetails(raw []byte) {
	if s.onDetails == nil {
		return
	}
	var report detailsReport
	if json.Unmarshal(raw, &report) != nil {
		return
	}
	d := &s.details
	if reportable(reportedModel, report.Model) {
		d.Model = report.Model
	}
	if d.ProviderID == "claude" {
		if reportable(reportedLabel, report.Version) {
			d.Version = report.Version
		}
		if reportable(reportedLabel, report.Permission) {
			d.PermissionMode = report.Permission
		}
		for _, tool := range report.Tools {
			switch tool {
			case "Read", "Glob", "Grep":
				if !slices.Contains(d.Tools, tool) {
					d.Tools = append(d.Tools, tool)
				}
			}
		}
		metric(&d.CachedTokens, report.Usage.Read)
		metric(&d.CacheWriteTokens, report.Usage.Write)
		metric(&d.CostUSD, report.Cost)
		metric(&d.Turns, report.Turns)
		metric(&d.DurationMS, report.Duration)
		metric(&d.APIDurationMS, report.API)
		d.recordModels(report.Models)
		if report.RateLimit != nil {
			d.recordLimit(*report.RateLimit)
		}
	} else {
		metric(&d.CachedTokens, report.Usage.Cached)
	}
	if reportable(reportedLabel, report.Effort) {
		d.Effort = report.Effort
	}
	if reportable(reportedLabel, report.Usage.Tier) {
		d.ServiceTier = report.Usage.Tier
	}
	metric(&d.InputTokens, report.Usage.Input)
	metric(&d.OutputTokens, report.Usage.Output)
	metric(&d.ReasoningTokens, report.Usage.Reasoning)
	s.publish()
}

// ModelUsage is the breakdown reported for a single model during a turn.
type ModelUsage struct {
	Model                                                     string
	InputTokens, OutputTokens, CachedTokens, CacheWriteTokens *int64
	ContextLimit, MaxOutputTokens, WebSearches                *int64
	CostUSD                                                   *float64
}

// RateLimit times are Unix seconds. Utilization is the reported fraction.
type RateLimit struct {
	Type, Status, OverageStatus string
	ResetsAt, OverageResetsAt   *int64
	Utilization                 *float64
	UsingOverage                *bool
}

func (d *Details) recordModels(models map[string]modelReport) {
	if len(models) == 0 {
		return
	}
	// Bound per-event snapshots while preserving the active model's limits.
	const maxModels = 32
	d.Models = nil
	for _, name := range slices.Sorted(maps.Keys(models)) {
		if !reportable(reportedModel, name) {
			continue
		}
		if len(d.Models) == maxModels {
			if name != d.Model {
				continue
			}
			d.Models = d.Models[:maxModels-1]
		}
		row := models[name]
		m := ModelUsage{Model: name}
		metric(&m.InputTokens, row.Input)
		metric(&m.OutputTokens, row.Output)
		metric(&m.CachedTokens, row.Cached)
		metric(&m.CacheWriteTokens, row.Write)
		metric(&m.ContextLimit, row.Context)
		metric(&m.MaxOutputTokens, row.MaxOutput)
		metric(&m.WebSearches, row.Searches)
		metric(&m.CostUSD, row.Cost)
		if d.Model == name {
			d.ContextLimit, d.MaxOutputTokens = m.ContextLimit, m.MaxOutputTokens
		}
		d.Models = append(d.Models, m)
	}
}

func (d *Details) recordLimit(r limitReport) {
	if !reportable(reportedLabel, r.Type) || !reportable(reportedLabel, r.Status) {
		return
	}
	window := RateLimit{Type: r.Type, Status: r.Status, UsingOverage: r.UsingOverage}
	if reportable(reportedLabel, r.OverageStatus) {
		window.OverageStatus = r.OverageStatus
	}
	metric(&window.ResetsAt, r.ResetsAt)
	metric(&window.OverageResetsAt, r.OverageResetsAt)
	metric(&window.Utilization, r.Utilization)
	i := slices.IndexFunc(d.RateLimits, func(existing RateLimit) bool { return existing.Type == window.Type })
	if i >= 0 {
		d.RateLimits[i] = window
	} else if len(d.RateLimits) < 32 {
		d.RateLimits = append(d.RateLimits, window)
	}
}
