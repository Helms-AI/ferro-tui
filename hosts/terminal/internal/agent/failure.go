package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// Only these locally authored hints cross the CLI boundary. The error
// carries no provider-supplied message, path, command, code, or stderr.
type failure uint8

const (
	unknownFailure failure = iota
	signIn
	throttled
	unavailableModel
	timedOut
)

func (f failure) Error() string {
	switch f {
	case signIn:
		return "Sign in with the CLI and retry"
	case throttled:
		return "Rate limited · wait, then retry"
	case unavailableModel:
		return "Model unavailable · choose one in F5"
	case timedOut:
		return "Timed out · shorten prompt or retry"
	default:
		return "Agent failed · check CLI and retry"
	}
}

func (f failure) Unwrap() error {
	if f == timedOut {
		return context.DeadlineExceeded
	}
	return nil
}

func contextFailure(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return timedOut
	}
	return err
}

// Error envelopes differ between the Codex CLI, Claude's agent process,
// and nested API events. Prefer status and code over free-form fallbacks.
type failureReport struct {
	Type       optional[string] `json:"type"`
	Code       optional[string] `json:"code"`
	ErrorCode  optional[string] `json:"error_code"`
	Status     optional[int]    `json:"status"`
	StatusCode optional[int]    `json:"status_code"`
	APIStatus  optional[int]    `json:"api_error_status"`
	Message    optional[string] `json:"message"`
}

func (e event) failed() bool {
	if e.IsError || e.Type == "error" || e.Type == "turn.failed" {
		return true
	}
	switch e.Type {
	case "result":
		return e.Subtype != "" && e.Subtype != "success"
	case "stream_event":
		return e.Event.Type == "error"
	case "assistant":
		return len(e.Error) > 0 && string(e.Error) != "null" && string(e.Error) != `""` && string(e.Error) != "false"
	}
	return false
}

func (e event) failure(raw []byte) failure {
	var outer, inner failureReport
	if json.Unmarshal(raw, &outer) != nil {
		return unknownFailure
	}
	nested := e.Error
	if e.Type == "stream_event" {
		nested = e.Event.Error
	}
	if len(nested) > 0 && json.Unmarshal(nested, &inner) != nil {
		// Claude's assistant.error may be a plain category string.
		_ = json.Unmarshal(nested, &inner.Code)
	}
	for _, r := range []failureReport{inner, outer} {
		for _, status := range []int{r.APIStatus.value, r.StatusCode.value, r.Status.value} {
			switch status {
			case 401:
				return signIn
			case 429:
				return throttled
			case 408, 504:
				return timedOut
			}
		}
	}
	for _, value := range []string{inner.Code.value, inner.ErrorCode.value, inner.Type.value, outer.Code.value, outer.ErrorCode.value, e.Subtype, inner.Message.value, outer.Message.value, e.Result} {
		if f := failureHint(value); f != unknownFailure {
			return f
		}
	}
	return unknownFailure
}

var separators = strings.NewReplacer("_", " ", "-", " ")

func failureHint(value string) failure {
	if value == "" {
		return unknownFailure
	}
	label := separators.Replace(strings.ToLower(value[:min(len(value), 512)]))
	switch {
	case strings.Contains(label, "authentication"), strings.Contains(label, "invalid api key"),
		strings.Contains(label, "unauthorized"), strings.Contains(label, "not logged in"), strings.Contains(label, "login required"):
		return signIn
	case strings.Contains(label, "rate limit"), strings.Contains(label, "too many requests"), strings.Contains(label, "usage limit"):
		return throttled
	case strings.Contains(label, "model not found"), strings.Contains(label, "model unavailable"),
		strings.Contains(label, "invalid model"), strings.Contains(label, "unsupported model"), strings.Contains(label, "model does not exist"):
		return unavailableModel
	case strings.Contains(label, "timeout"), strings.Contains(label, "timed out"), strings.Contains(label, "deadline exceeded"):
		return timedOut
	}
	return unknownFailure
}
