package agent_test

import (
	"slices"
	"testing"
)

func TestClaudeNestedUsageAndResultPrecedence(t *testing.T) {
	reports := reportDetails(t, "claude", `{"type":"stream_event","event":{"type":"message_start","message":{"model":"initial","id":"private","usage":{"input_tokens":310,"cache_read_input_tokens":90,"cache_creation_input_tokens":4,"output_tokens":0}}}}
{"type":"stream_event","event":{"type":"message_delta","usage":{"output_tokens":15}}}
{"type":"assistant","message":{"model":"updated","usage":{"input_tokens":310,"output_tokens":15,"service_tier":"standard"},"content":[{"type":"text","text":"private"}]}}
{"type":"result","result":"OK","usage":{"input_tokens":625,"output_tokens":24,"cache_read_input_tokens":105}}
{"type":"assistant","message":{"model":"late","usage":{"input_tokens":1,"output_tokens":99}}}`)
	if len(reports) < 4 {
		t.Fatalf("expected live message start, delta, assistant and final reports, got %d", len(reports))
	}
	first, second, third, last := reports[0], reports[1], reports[2], reports[len(reports)-1]
	if !first.MessageUsage || !second.MessageUsage || !third.MessageUsage || last.MessageUsage {
		t.Fatal("message-level metrics misidentified as request totals")
	}
	if first.Model != "initial" || third.Model != "updated" || last.Model != "updated" || third.ServiceTier != "standard" {
		t.Fatal("incorrect model or tier", reports)
	}
	checkMetric(t, "initial cache writes", first.CacheWriteTokens, 4)
	checkMetric(t, "initial output", first.OutputTokens, 0)
	checkMetric(t, "intermediate input", second.InputTokens, 310)
	checkMetric(t, "intermediate output", second.OutputTokens, 15)
	checkMetric(t, "final input", last.InputTokens, 625)
	checkMetric(t, "final output", last.OutputTokens, 24)
	checkMetric(t, "final cache reads", last.CachedTokens, 105)
	if last.CacheWriteTokens != nil {
		t.Fatal("message cache write mixed into authoritative totals")
	}
}

func TestClaudeMessageUsageWithoutTotals(t *testing.T) {
	reports := reportDetails(t, "claude", `{"type":"assistant","message":{"model":"one","usage":{"input_tokens":8,"output_tokens":4},"id":"private"}}
{"type":"stream_event","event":{"type":"message_start","message":{"model":"two","usage":{"input_tokens":5}}}}
{"type":"user","message":{"model":"private","usage":{"input_tokens":66}}}
{"type":"result","result":"OK","usage":{"input_tokens":"invalid"},"total_cost_usd":0.01}`)
	d := reports[len(reports)-1]
	if d.Model != "two" || d.OutputTokens != nil || !d.MessageUsage {
		t.Fatal("message usage crossed boundaries", d)
	}
	checkMetric(t, "last message input", d.InputTokens, 5)
	checkMetric(t, "cost", d.CostUSD, 0.01)
}

func TestOptionalUsageFieldsAreIndependent(t *testing.T) {
	for _, id := range []string{"codex", "claude"} {
		t.Run(id, func(t *testing.T) {
			events := `{"type":"item.completed","item":{"type":"agent_message","text":"OK"}}
{"type":"turn.completed","model":"gpt-test","usage":{"input_tokens":"private","output_tokens":13,"cached_input_tokens":[],"reasoning_output_tokens":1.5,"service_tier":false},"effort":"medium"}`
			if id == "claude" {
				events = `{"type":"system","subtype":"init","model":"claude-test","tools":["Read",{}, "Grep"],"claude_code_version":{}}
{"type":"rate_limit_event","rate_limit_info":{"rateLimitType":"five_hour","status":"allowed_warning","isUsingOverage":"false","utilization":"unknown","resetsAt":123456}}
{"type":"result","result":"OK","total_cost_usd":0.12,"effort":"medium","duration_ms":[],"usage":{"input_tokens":"private","output_tokens":13,"cache_read_input_tokens":{},"service_tier":false},"modelUsage":{"bad":true,"claude-test":{"inputTokens":false,"outputTokens":17},"other":{"outputTokens":9}}}`
			}
			reports := reportDetails(t, id, events)
			d := reports[len(reports)-1]
			if d.Model == "" || d.Effort != "medium" || d.InputTokens != nil || d.CachedTokens != nil || d.DurationMS != nil || d.ReasoningTokens != nil || d.ServiceTier != "" {
				t.Fatal("optional fields were lost or fabricated", d)
			}
			checkMetric(t, "output", d.OutputTokens, 13)
			if id == "claude" {
				checkMetric(t, "cost", d.CostUSD, 0.12)
				if !slices.Equal(d.Tools, []string{"Read", "Grep"}) || len(d.RateLimits) != 1 || len(d.Models) != 2 || d.Models[0].InputTokens != nil {
					t.Fatal("nested metric collateral", d)
				}
				if d.RateLimits[0].Utilization != nil || d.RateLimits[0].UsingOverage != nil {
					t.Fatal("invalid rate values became zero or false")
				}
				checkMetric(t, "reset", d.RateLimits[0].ResetsAt, 123456)
				checkMetric(t, "model output", d.Models[0].OutputTokens, 17)
			}
		})
	}
}

func TestClaudeAssistantSnapshotsStayWithTheirMessage(t *testing.T) {
	reports := reportDetails(t, "claude", `{"type":"assistant","message":{"id":"private-one","model":"one","usage":{"input_tokens":8,"output_tokens":4}}}
{"type":"assistant","message":{"id":"private-one","usage":{"output_tokens":5}}}
{"type":"assistant","message":{"id":"private-two","model":"two","usage":{"input_tokens":9}}}
{"type":"result","result":"OK"}`)
	if len(reports) < 4 {
		t.Fatal("missing nested reports")
	}
	checkMetric(t, "same-message input", reports[1].InputTokens, 8)
	checkMetric(t, "same-message output", reports[1].OutputTokens, 5)
	last := reports[len(reports)-1]
	if last.OutputTokens != nil || !last.MessageUsage {
		t.Fatal("another message's output survived", last)
	}
	checkMetric(t, "second message input", last.InputTokens, 9)
}
