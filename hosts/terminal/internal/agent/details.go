package agent

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"time"
)

// Details is a sanitized snapshot for one invocation. A missing numeric value
// means the provider did not report it, distinct from a reported zero.
type Details struct {
	ProviderID, Model, Version          string
	PermissionMode, Effort, ServiceTier string
	Tools                               []string
	ToolCalls                           int
	// MessageUsage marks the latest Claude message's token counts when
	// request-wide totals have not yet been reported.
	MessageUsage bool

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

// The wire format evolves independently for each provider. Decode optional
// metadata one field at a time, keeping an ill-typed value absent rather
// than allowing a partial decode to masquerade as a reported zero.
type optional[T comparable] struct {
	value T
}

func (f *optional[T]) UnmarshalJSON(data []byte) error {
	var value T
	*f = optional[T]{}
	if json.Unmarshal(data, &value) == nil {
		f.value = value
	}
	return nil
}

// Keep metadata separate from the answer decoder. A provider adding a
// new usage shape must not make an otherwise valid answer unreadable.
type tokenReport struct {
	Input     optional[*int64] `json:"input_tokens"`
	Output    optional[*int64] `json:"output_tokens"`
	Cached    optional[*int64] `json:"cached_input_tokens"`
	Read      optional[*int64] `json:"cache_read_input_tokens"`
	Write     optional[*int64] `json:"cache_creation_input_tokens"`
	Reasoning optional[*int64] `json:"reasoning_output_tokens"`
	Tier      optional[string] `json:"service_tier"`
}

type modelReport struct {
	Context   optional[*int64]   `json:"contextWindow"`
	MaxOutput optional[*int64]   `json:"maxOutputTokens"`
	Input     optional[*int64]   `json:"inputTokens"`
	Output    optional[*int64]   `json:"outputTokens"`
	Cached    optional[*int64]   `json:"cacheReadInputTokens"`
	Write     optional[*int64]   `json:"cacheCreationInputTokens"`
	Searches  optional[*int64]   `json:"webSearchRequests"`
	Cost      optional[*float64] `json:"costUSD"`
}

type limitReport struct {
	Type            optional[string]   `json:"rateLimitType"`
	Status          optional[string]   `json:"status"`
	OverageStatus   optional[string]   `json:"overageStatus"`
	ResetsAt        optional[*int64]   `json:"resetsAt"`
	OverageResetsAt optional[*int64]   `json:"overageResetsAt"`
	UsingOverage    optional[*bool]    `json:"isUsingOverage"`
	Utilization     optional[*float64] `json:"utilization"`
}

type detailsReport struct {
	Model      optional[string]       `json:"model"`
	Version    optional[string]       `json:"claude_code_version"`
	Permission optional[string]       `json:"permissionMode"`
	Effort     optional[string]       `json:"effort"`
	Tools      json.RawMessage        `json:"tools"`
	Usage      optional[tokenReport]  `json:"usage"`
	RateLimit  optional[*limitReport] `json:"rate_limit_info"`
	Models     json.RawMessage        `json:"modelUsage"`
	Turns      optional[*int64]       `json:"num_turns"`
	Duration   optional[*int64]       `json:"duration_ms"`
	API        optional[*int64]       `json:"duration_api_ms"`
	Cost       optional[*float64]     `json:"total_cost_usd"`
}

var (
	reportedModel     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._:-]{0,159}(\[1m\])?$`)
	reportedLabel     = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)
	privateIdentifier = regexp.MustCompile(`(?i)^(sk-|gh[pousr]_|github_pat_|xox[baprs]-|[0-9a-f]{32,}$|[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$)`)
)

func reportable(pattern *regexp.Regexp, label string) bool {
	return pattern.MatchString(label) && !privateIdentifier.MatchString(label)
}

func metric[T int64 | float64](dest **T, source optional[*T]) {
	if source.value != nil && *source.value >= 0 {
		*dest = source.value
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
	if reportable(reportedModel, report.Model.value) {
		d.Model = report.Model.value
	}
	if d.ProviderID == "claude" {
		if reportable(reportedLabel, report.Version.value) {
			d.Version = report.Version.value
		}
		if reportable(reportedLabel, report.Permission.value) {
			d.PermissionMode = report.Permission.value
		}
		var tools []optional[string]
		_ = json.Unmarshal(report.Tools, &tools)
		for _, rawTool := range tools {
			tool := rawTool.value
			switch tool {
			case "Read", "Glob", "Grep":
				if !slices.Contains(d.Tools, tool) {
					d.Tools = append(d.Tools, tool)
				}
			}
		}
		metric(&d.CostUSD, report.Cost)
		metric(&d.Turns, report.Turns)
		metric(&d.DurationMS, report.Duration)
		metric(&d.APIDurationMS, report.API)
		var models map[string]optional[*modelReport]
		if json.Unmarshal(report.Models, &models) == nil {
			d.recordModels(models)
		}
		if report.RateLimit.value != nil {
			d.recordLimit(*report.RateLimit.value)
		}
	}
	if reportable(reportedLabel, report.Effort.value) {
		d.Effort = report.Effort.value
	}
	d.applyUsage(report.Usage.value, false)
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
	ObservedAt                  time.Time
	Type, Status, OverageStatus string
	ResetsAt, OverageResetsAt   *int64
	Utilization                 *float64
	UsingOverage                *bool
}

func (d *Details) recordModels(models map[string]optional[*modelReport]) {
	if len(models) == 0 {
		return
	}
	// Bound per-event snapshots while preserving the active model's limits.
	const maxModels = 32
	d.Models = nil
	for _, name := range slices.Sorted(maps.Keys(models)) {
		if models[name].value == nil || !reportable(reportedModel, name) {
			continue
		}
		if len(d.Models) == maxModels {
			if name != d.Model {
				continue
			}
			d.Models = d.Models[:maxModels-1]
		}
		row := models[name].value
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
	if !reportable(reportedLabel, r.Type.value) || !reportable(reportedLabel, r.Status.value) {
		return
	}
	window := RateLimit{Type: r.Type.value, Status: r.Status.value, UsingOverage: r.UsingOverage.value, ObservedAt: time.Now()}
	if reportable(reportedLabel, r.OverageStatus.value) {
		window.OverageStatus = r.OverageStatus.value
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
