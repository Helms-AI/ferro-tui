package agent_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

func reportDetails(t *testing.T, id, events string) []agent.Details {
	t.Helper()
	req := request(t, id, "/bin/cat <<'DATA'\n"+events+"\nDATA")
	var reports []agent.Details
	req.OnDetails = func(d agent.Details) { reports = append(reports, d) }
	text, err := run(req)
	if err != nil || text != "OK" {
		t.Fatalf("activity changed the answer: %q %v", text, err)
	}
	if len(reports) == 0 {
		t.Fatal("missing provider facts")
	}
	for _, report := range reports {
		if report.ProviderID != id || strings.Contains(fmt.Sprint(report), "private") {
			t.Fatal("wrong provider or private fields in report", report)
		}
	}
	return reports
}
func checkMetric[T int64 | float64](t *testing.T, name string, value *T, want T) {
	t.Helper()
	if value == nil {
		t.Fatalf("missing %s", name)
	}
	if *value != want {
		t.Fatalf("%s = %v, want %v", name, *value, want)
	}
}
func TestClaudeReportedFacts(t *testing.T) {
	reports := reportDetails(t, "claude", `{"type":"system","subtype":"init","session_id":"private","model":"claude-mini","tools":["Read","Glob","Grep","Read","mcp__private__tool"],"permissionMode":"plan","claude_code_version":"2.1.358","effort":"high","apiKeySource":"private"}
{"type":"stream_event","event":{"type":"content_block_start","content_block":{"type":"tool_use","id":"private","name":"Read"}}}
{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Read","id":"private"}]}}
{"type":"result","result":"OK","total_cost_usd":0.21,"duration_ms":1234,"duration_api_ms":1080,"num_turns":2,"usage":{"input_tokens":18,"output_tokens":21,"cache_read_input_tokens":11,"cache_creation_input_tokens":0,"service_tier":"standard"},"modelUsage":{"other":{"contextWindow":555},"claude-mini":{"contextWindow":200000}}}`)
	d := reports[len(reports)-1]
	if d.Model != "claude-mini" || d.Version != "2.1.358" || d.PermissionMode != "plan" || d.Effort != "high" || d.ServiceTier != "standard" || d.ToolCalls != 1 || !slices.Equal(d.Tools, []string{"Read", "Glob", "Grep"}) {
		t.Fatal(d)
	}
	if reports[0].ToolCalls != 0 || reports[0].CostUSD != nil {
		t.Fatal("later telemetry changed earlier snapshot")
	}
	checkMetric(t, "input", d.InputTokens, 18)
	checkMetric(t, "output", d.OutputTokens, 21)
	checkMetric(t, "cached", d.CachedTokens, 11)
	checkMetric(t, "created", d.CacheWriteTokens, 0)
	checkMetric(t, "context window", d.ContextLimit, 200000)
	checkMetric(t, "turns", d.Turns, 2)
	checkMetric(t, "duration", d.DurationMS, 1234)
	checkMetric(t, "API time", d.APIDurationMS, 1080)
	checkMetric(t, "cost", d.CostUSD, 0.21)
	if d.ReasoningTokens != nil {
		t.Fatal("missing usage fabricated")
	}
}
func TestCodexReportedFacts(t *testing.T) {
	reports := reportDetails(t, "codex", `{"type":"thread.started","thread_id":"private"}
{"type":"item.started","item":{"type":"command_execution","command":"cat private"}}
{"type":"item.completed","item":{"type":"command_execution","aggregated_output":"private"}}
{"type":"item.completed","item":{"type":"agent_message","text":"OK"}}
{"type":"turn.completed","usage":{"input_tokens":100,"cached_input_tokens":70,"output_tokens":12,"reasoning_output_tokens":8}}`)
	d := reports[len(reports)-1]
	if d.ToolCalls != 1 || d.CostUSD != nil || d.Model != "" || d.ContextLimit != nil {
		t.Fatal(d)
	}
	checkMetric(t, "input", d.InputTokens, 100)
	checkMetric(t, "output", d.OutputTokens, 12)
	checkMetric(t, "cached", d.CachedTokens, 70)
	checkMetric(t, "reasoning", d.ReasoningTokens, 8)
}
func TestUnsafeFactsIgnored(t *testing.T) {
	reports := reportDetails(t, "claude", `{"type":"system","subtype":"init","model":"\u001b[31mprivate","permissionMode":"ABC private","claude_code_version":"private token","tools":["MCP-private"]}
{"type":"result","result":"OK","duration_ms":-1,"total_cost_usd":-1.0,"usage":{"input_tokens":-99,"service_tier":"private key"}}`)
	d := reports[len(reports)-1]
	if d.InputTokens != nil || d.CostUSD != nil || d.DurationMS != nil {
		t.Fatal("negative metric accepted", d)
	}
}

func TestMultipleModelsAndRateWindows(t *testing.T) {
	reports := reportDetails(t, "claude", `{"type":"system","subtype":"init","model":"claude-mini","claude_code_version":"2.1.358"}
{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","resetsAt":1750098601,"rateLimitType":"five_hour","utilization":0.25}}
{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","rateLimitType":"seven_day"}}
{"type":"rate_limit_event","rate_limit_info":{"status":"allowed_warning","resetsAt":1750098600,"rateLimitType":"five_hour","utilization":0.8,"overageStatus":"rejected","overageResetsAt":1750098642,"isUsingOverage":false}}
{"type":"result","result":"OK","modelUsage":{"other":{"contextWindow":55000,"webSearchRequests":0},"claude-mini":{"contextWindow":200000,"maxOutputTokens":8192,"inputTokens":8,"outputTokens":15,"cacheReadInputTokens":71,"cacheCreationInputTokens":22,"costUSD":0.005},"private key":{"outputTokens":8}}}`)
	d := reports[len(reports)-1]
	if len(d.Models) != 2 || d.Models[0].Model != "claude-mini" || d.Models[1].Model != "other" {
		t.Fatal("unstable model breakdown", d.Models)
	}
	m := d.Models[0]
	checkMetric(t, "model input", m.InputTokens, 8)
	checkMetric(t, "model output", m.OutputTokens, 15)
	checkMetric(t, "model cache reads", m.CachedTokens, 71)
	checkMetric(t, "model cache writes", m.CacheWriteTokens, 22)
	checkMetric(t, "model cost", m.CostUSD, 0.005)
	checkMetric(t, "model context", m.ContextLimit, 200000)
	checkMetric(t, "model output limit", m.MaxOutputTokens, 8192)
	checkMetric(t, "other web searches", d.Models[1].WebSearches, 0)
	checkMetric(t, "output limit", d.MaxOutputTokens, 8192)
	if len(d.RateLimits) != 2 || d.RateLimits[0].Type != "five_hour" || d.RateLimits[0].Status != "allowed_warning" || d.RateLimits[1].Type != "seven_day" {
		t.Fatal("rate windows", d.RateLimits)
	}
	r := d.RateLimits[0]
	checkMetric(t, "reset", r.ResetsAt, 1750098600)
	checkMetric(t, "usage", r.Utilization, 0.8)
	checkMetric(t, "overage reset", r.OverageResetsAt, 1750098642)
	if r.UsingOverage == nil || *r.UsingOverage || r.OverageStatus != "rejected" {
		t.Fatal("missing overage", r)
	}
	if reports[1].RateLimits[0].Status != "allowed" {
		t.Fatal("later event mutated earlier snapshot")
	}
}

func TestOptionalFactsDoNotBreakAnswers(t *testing.T) {
	req := request(t, "codex", `/bin/cat <<'DATA'
{"type":"item.started","item":{"type":"command_execution","id":42,"command":["read","private"]}}
{"type":"item.completed","item":{"type":"agent_message","text":"OK"}}
{"type":"turn.completed","usage":{"input_tokens":"unknown"}}
DATA`)
	req.OnActivity = func(agent.Activity) {}
	req.OnDetails = func(agent.Details) {}
	if text, err := run(req); err != nil || text != "OK" {
		t.Fatal("unsupported metadata shape hid valid reply", text, err)
	}
}

func TestLongContextModelNameAndClaudeLimits(t *testing.T) {
	reports := reportDetails(t, "claude", `{"type":"system","subtype":"init","model":"claude-mini[1m]","session_id":"private","tools":["Read"]}
{"type":"result","result":"OK","modelUsage":{"claude-mini[1m]":{"contextWindow":1000000,"maxOutputTokens":8192},"relative/private.txt":{"contextWindow":300}}}`)
	d := reports[len(reports)-1]
	if d.Model != "claude-mini[1m]" || len(d.Models) != 1 || d.Models[0].Model != "claude-mini[1m]" {
		t.Fatal("incorrect extended-context model", d)
	}
	checkMetric(t, "model context", d.ContextLimit, 1000000)
}

func TestOllamaContextFromLocalModelCheck(t *testing.T) {
	req := request(t, "ollama", `
if [ "$1" = "show" ]; then
    /bin/cat <<'DATA'
  Model
    architecture        llama
    parameters          7.2B
    context length      32768
    embedding length    4096
    quantization        Q4_K_M

  System
    private
    context length       1
    architecture        private
DATA
    exit 0
fi
printf 'OK'
`)
	req.Model = "test-model:7b"
	var details agent.Details
	req.OnDetails = func(d agent.Details) { details = d }
	if text, err := run(req); err != nil || text != "OK" {
		t.Fatalf("unexpected Ollama reply %q %v", text, err)
	}
	if details.ProviderID != "ollama" || details.Model != req.Model || strings.Contains(fmt.Sprint(details), "private") {
		t.Fatal("incorrect or unsafe Ollama metadata", details)
	}
	checkMetric(t, "local model context", details.ContextLimit, 32768)
	checkMetric(t, "local embedding length", details.EmbeddingLength, 4096)
	if details.Architecture != "llama" || details.Quantization != "Q4_K_M" || details.Parameters != "7.2B" {
		t.Fatal("missing Ollama model details", details)
	}
}

func TestOllamaModelCheckRejectsUnsupportedOutput(t *testing.T) {
	for _, table := range []string{
		"  Model\n    architecture /private/path\n    quantization bad\x1b[0m\n    embedding length -1\n    parameters secret\n    context length unknown",
		"  License\n    architecture private\n    context length 100",
		strings.Repeat(" ", 5000) + "Model\n    architecture private\n    context length 1",
	} {
		req := request(t, "ollama", "if [ \"$1\" = \"show\" ]; then\n/bin/cat <<'DATA'\n"+table+"\nDATA\nelse\n  printf OK\nfi")
		req.Model = "test-model:7b"
		var details agent.Details
		req.OnDetails = func(d agent.Details) { details = d }
		if text, err := run(req); err != nil || text != "OK" {
			t.Fatalf("unsupported show output hid a valid answer %q %v", text, err)
		}
		if details.ContextLimit != nil || details.EmbeddingLength != nil || details.Architecture != "" || details.Parameters != "" || details.Quantization != "" {
			t.Fatal("unexpected Ollama metadata", details)
		}
	}
}

func TestProviderMetadataBoundsAndCredentialShapedValues(t *testing.T) {
	var models strings.Builder
	for i := 0; i < 48; i++ {
		fmt.Fprintf(&models, `"model-%d":{"contextWindow":8},`, i)
	}
	reports := reportDetails(t, "claude", `{"type":"system","subtype":"init","model":"z-model","claude_code_version":"sk-private","permissionMode":"ghp_private"}
{"type":"result","result":"OK","modelUsage":{`+models.String()+`"sk-private":{"contextWindow":8},"z-model":{"contextWindow":900}}}`)
	d := reports[len(reports)-1]
	if len(d.Models) > 32 || len(d.Models) == 0 || d.Models[len(d.Models)-1].Model != "z-model" {
		t.Fatal("model breakdown omitted primary model or exceeded its bound", len(d.Models))
	}
	checkMetric(t, "primary context", d.ContextLimit, 900)
}

func TestIdentifyingFieldsNeverEnterModelReport(t *testing.T) {
	reports := reportDetails(t, "claude", `{"type":"system","subtype":"init","model":"sk-ant-private","effort":"ghp_private"}
{"type":"result","result":"OK","modelUsage":{"12345678-1234-1234-1234-1234567890ab":{"contextWindow":8}}}`)
	d := reports[len(reports)-1]
	if d.Model != "" || d.Effort != "" || len(d.Models) != 0 {
		t.Fatal("unsafe metadata", d)
	}
}
