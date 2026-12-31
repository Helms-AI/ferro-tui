package agent

import "encoding/json"

// Claude can repeat a message in a stream event and an assistant message.
// Both carry snapshots, never increments. A result reports request totals.
type messageReport struct {
	ID    optional[string]      `json:"id"`
	Model optional[string]      `json:"model"`
	Usage optional[tokenReport] `json:"usage"`
}

type messageEvent struct {
	Message messageReport         `json:"message"`
	Usage   optional[tokenReport] `json:"usage"`
}

type messageEnvelope struct {
	Message messageReport `json:"message"`
	Event   messageEvent  `json:"event"`
}

func (s *activityStream) readMessage(e event, raw []byte) {
	if s.onDetails == nil || s.finalReport {
		return
	}
	var envelope messageEnvelope
	if json.Unmarshal(raw, &envelope) != nil {
		return
	}
	report := envelope.Message
	d := &s.details
	if e.Type == "stream_event" {
		switch e.Event.Type {
		case "message_start":
			report = envelope.Event.Message
		case "message_delta":
			report = messageReport{Usage: envelope.Event.Usage}
		}
	}
	id := report.ID.value
	if len(id) > 256 {
		id = ""
	}
	start := e.Event.Type == "message_start"
	if d.MessageUsage && (start || id != "" && s.messageID != "" && id != s.messageID) {
		d.clearMessageUsage()
	}
	if start || id != "" {
		s.messageID = id
	}
	if model := report.Model.value; reportable(reportedModel, model) {
		d.Model = model
	}
	d.applyUsage(report.Usage.value, true)
	s.publish()
}

func (d *Details) clearMessageUsage() {
	d.InputTokens, d.OutputTokens, d.CachedTokens = nil, nil, nil
	d.CacheWriteTokens, d.ReasoningTokens = nil, nil
	d.MessageUsage = false
}

func (d *Details) applyUsage(u tokenReport, message bool) {
	if reportable(reportedLabel, u.Tier.value) {
		d.ServiceTier = u.Tier.value
	}
	cache, write := u.Cached, optional[*int64]{}
	if d.ProviderID == "claude" {
		cache, write = u.Read, u.Write
	}
	for _, count := range []optional[*int64]{u.Input, u.Output, cache, write, u.Reasoning} {
		if count.value != nil && *count.value >= 0 {
			if d.MessageUsage && !message {
				d.clearMessageUsage()
			}
			d.MessageUsage = message
			break
		}
	}
	metric(&d.InputTokens, u.Input)
	metric(&d.OutputTokens, u.Output)
	metric(&d.CachedTokens, cache)
	metric(&d.CacheWriteTokens, write)
	metric(&d.ReasoningTokens, u.Reasoning)
}
