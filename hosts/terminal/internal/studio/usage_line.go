package studio

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
)

// Keep full precision in /details. The transcript has one line and drops
// whole secondary fields before it would split a number or a token label.
type usageLine struct {
	left   int
	fields []string
}

func (u *usageLine) add(field string) bool {
	cols := width(field)
	if cols == 0 || cols > u.left {
		return false
	}
	u.fields = append(u.fields, field)
	u.left -= cols + 3
	return true
}

func briefDuration(ms int64) string {
	if ms < 1000 {
		return elapsedLabel(ms)
	}
	if ms < 59950 {
		return elapsedLabel((ms + 50) / 100 * 100)
	}
	seconds := ms / 1000
	if ms%1000 >= 500 {
		seconds++
	}
	if seconds >= 3600 {
		return fmt.Sprintf("%dh %dm %ds", seconds/3600, seconds/60%60, seconds%60)
	}
	return fmt.Sprintf("%dm %ds", seconds/60, seconds%60)
}

func briefCost(usd float64) string {
	if usd > 0 && usd < 0.01 {
		return "<$0.01"
	}
	return "$" + strconv.FormatFloat(usd, 'f', 2, 64)
}

func cacheCount(count int64) string {
	// Only use a suffix if it preserves the exact count. Rounding can
	// otherwise make the cached portion appear larger than the input.
	if count < 10000 || count%100 != 0 {
		return tokenCount(count)
	}
	v := strconv.FormatInt(count/1000, 10)
	if count%1000 != 0 {
		v += "." + strconv.FormatInt(count%1000/100, 10)
	}
	return v + "k"
}

func (u *usageLine) tokens(d agent.Details) {
	var output string
	if d.OutputTokens != nil {
		output = tokenCount(*d.OutputTokens) + " out"
	}
	if d.InputTokens != nil {
		input := tokenCount(*d.InputTokens) + " in"
		// Codex counts cache hits inside input. Reserve room for output before
		// adding that breakdown. Claude reports reads and writes separately.
		if d.ProviderID == "codex" && d.CachedTokens != nil && *d.CachedTokens > 0 {
			breakdown := input + " (" + cacheCount(*d.CachedTokens) + " cached)"
			room := u.left
			if output != "" {
				room -= width(output) + 3
			}
			if width(breakdown) <= room {
				input = breakdown
			}
		}
		u.add(input)
	}
	u.add(output)
	showedRead := false
	if d.CachedTokens != nil && (d.ProviderID != "codex" || d.InputTokens == nil) {
		if *d.CachedTokens > 0 || d.InputTokens == nil {
			showedRead = u.add(cacheCount(*d.CachedTokens) + " cache read")
		}
	}
	if d.CacheWriteTokens != nil && (*d.CacheWriteTokens > 0 || d.InputTokens == nil) {
		label := " cache writes"
		if showedRead {
			label = " written"
		}
		u.add(cacheCount(*d.CacheWriteTokens) + label)
	}
}

func (r *requestReport) summary(cols int) string {
	if r == nil || r.state != requestComplete || cols <= 0 {
		return ""
	}
	d := r.details
	line := usageLine{left: cols}
	if d.MessageUsage {
		line.left -= width("Message · ")
	}
	line.tokens(d)
	if d.DurationMS != nil {
		line.add(briefDuration(*d.DurationMS))
	}
	if d.CostUSD != nil {
		line.add(briefCost(*d.CostUSD))
	}
	if len(line.fields) == 0 {
		return fit(d.Model, cols)
	}
	text := strings.Join(line.fields, " · ")
	if d.MessageUsage {
		text = "Message · " + text
	}
	if d.Model != "" && width(d.Model) <= line.left {
		text = d.Model + " · " + text
	}
	return text
}
