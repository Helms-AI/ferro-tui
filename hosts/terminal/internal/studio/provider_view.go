package studio

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/gdamore/tcell/v2"
)

const detailsMenu = "Provider details"

type providerView struct {
	id       string
	expanded bool
	page     int
	versions map[string]string
	previous map[string]*requestReport
	selected *requestReport
	limits   rateWindows
}

func (v *providerView) remember(d *requestReport) {
	if d == nil || d.details.ProviderID == "" {
		return
	}
	if v.previous == nil {
		v.previous = make(map[string]*requestReport)
	}
	v.previous[d.details.ProviderID] = d
}

func (w *workspace) providerDetails(id string) {
	if len(w.agents) == 0 {
		w.notice = "No providers found · F5 to refresh"
		return
	}
	if id == "" {
		id = w.provider().ID
		if n := w.active(); n.Pane == "agent" {
			id = n.Agent
		}
		if id == "" {
			id = w.agents[0].ID
		}
	}
	for _, p := range w.agents {
		if strings.EqualFold(id, p.ID) || strings.EqualFold(id, p.Name) {
			if w.menu != detailsMenu {
				w.inspector.expanded = false
			}
			w.inspector.id = p.ID
			w.inspector.selected = nil
			w.menuAt(detailsMenu)
			return
		}
	}
	w.notice = "Provider unavailable · /details to browse"
}

func (w *workspace) providerHint(cols int) string {
	toggle, compact := "d All fields", "d All"
	if w.inspector.expanded {
		toggle, compact = "d Overview", "d Overview"
	}
	var full, short, minimal string
	if len(w.agents) > 1 {
		full, short, minimal = "←→ Provider   ", "←→ Agent  ", "←→  "
	}
	if len(w.reports(w.inspector.id).older) > 0 {
		full += "[ Older   ] Newer   "
		short += "[] Turn  "
		minimal += "[]  "
	}
	var probe, shortProbe string
	if index := w.inspected(); index >= 0 && w.agents[index].Path != "" {
		probe, shortProbe = "   v CLI version", "  v CLI"
	}
	for _, hint := range []string{
		full + toggle + "   ↑↓ Scroll" + probe + "   Esc Back",
		short + toggle + "  ↑↓" + shortProbe + "  Esc",
	} {
		if width(hint) <= cols-2 {
			return hint
		}
	}
	return minimal + compact + "  ↑↓" + shortProbe + "  Esc"
}

func (w *workspace) inspected() int {
	return slices.IndexFunc(w.agents, func(p agent.Provider) bool { return p.ID == w.inspector.id })
}

func (w *workspace) providerKey(k *tcell.EventKey) {
	i := w.inspected()
	if i < 0 {
		w.menuAt("")
		return
	}
	switch k.Key() {
	case tcell.KeyLeft, tcell.KeyBacktab, tcell.KeyTab, tcell.KeyRight:
		delta := 1
		if k.Key() == tcell.KeyLeft || k.Key() == tcell.KeyBacktab {
			delta = -1
		}
		w.providerDetails(w.agents[(i+delta+len(w.agents))%len(w.agents)].ID)
	case tcell.KeyUp:
		w.scroll = max(0, w.scroll-1)
	case tcell.KeyDown:
		w.scroll++
	case tcell.KeyPgUp:
		w.scroll = max(0, w.scroll-max(1, w.inspector.page))
	case tcell.KeyPgDn:
		w.scroll += max(1, w.inspector.page)
	case tcell.KeyHome:
		w.scroll = 0
	case tcell.KeyEnd:
		w.scroll = 1 << 20
	case tcell.KeyRune:
		switch k.Rune() {
		case '[':
			w.browseReport(1)
		case ']':
			w.browseReport(-1)
		case 'd':
			w.inspector.expanded = !w.inspector.expanded
			w.scroll = 0
		case 'v':
			w.checkVersion(w.agents[i])
		}
	}
}

type cliVersion struct{ path, version string }
type versionOutput []byte

func (b *versionOutput) Write(data []byte) (int, error) {
	*b = append(*b, data[:min(len(data), 1024-len(*b))]...)
	return len(data), nil
}

var versionPattern = regexp.MustCompile(`(?m)^(?:codex-cli |ollama version is |v)?([0-9]+\.[0-9]+\.[0-9]+(?:[-.][0-9A-Za-z.-]+)?)(?: \(Claude Code\))?\r?$`)

func (w *workspace) checkVersion(p agent.Provider) {
	const loading = "Checking…"
	v := &w.inspector
	if v.versions == nil {
		v.versions = make(map[string]string)
	}
	if p.Path == "" || v.versions[p.Path] == loading {
		return
	}
	v.versions[p.Path] = loading
	post := w.updates
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, p.Path, "--version")
		var out versionOutput
		cmd.Stdout, cmd.Stderr = &out, &out
		cmd.WaitDelay = 100 * time.Millisecond
		result := cliVersion{p.Path, "Unavailable"}
		if err := cmd.Run(); err == nil {
			if parts := versionPattern.FindSubmatch(out); len(parts) == 2 && len(parts[1]) <= 48 {
				result.version = string(parts[1])
			}
		}
		post <- update{version: &result}
	}()
}

type providerRow struct {
	line
	value string
}

type providerRows struct {
	palette
	expanded bool
	cols     int
	rows     []providerRow
}

func (r *providerRows) section(title string) {
	if len(r.rows) > 0 {
		r.rows = append(r.rows, providerRow{})
	}
	r.rows = append(r.rows, providerRow{line: line{title, r.Text, true}})
}
func (r *providerRows) field(label, value string) {
	if value == "" {
		return
	}
	if 20+width(value) > r.cols {
		r.rows = append(r.rows, providerRow{line: line{label, r.Muted, false}})
		for _, row := range wrap(value, r.cols-2) {
			r.rows = append(r.rows, providerRow{line: line{"  " + row, r.Text, false}})
		}
		return
	}
	r.rows = append(r.rows, providerRow{line: line{label, r.Muted, false}, value: value})
}
func (r *providerRows) draw(p painter, box rect, offset int) {
	for i, row := range r.rows[min(offset, len(r.rows)):] {
		if i >= box.h {
			break
		}
		p.line(box, i, row.s, row.color, p.Canvas, row.strong)
		if row.value != "" {
			p.text(box.x+22, box.y+i, box.w-24, row.value, r.Text, p.Canvas, false)
		}
	}
}

// Place each complete group in the shorter column. On small terminals
// the same groups run in reading order in a single scrolling view.
func (r *providerRows) columns(wide bool) (providerRows, providerRows) {
	if !wide {
		return *r, providerRows{}
	}
	left, right := providerRows{palette: r.palette}, providerRows{palette: r.palette}
	for groups := r.rows; len(groups) > 0; {
		end := 1
		for end < len(groups) && !groups[end].strong {
			end++
		}
		column := &left
		if len(right.rows) < len(left.rows) {
			column = &right
		}
		column.rows = append(column.rows, groups[:end]...)
		groups = groups[end:]
	}
	return left, right
}

func reportLabel(raw string) string {
	switch raw {
	case "":
		return ""
	case "seven_day":
		return "Seven days"
	case "five_hour":
		return "Five hours"
	}
	label := strings.ReplaceAll(raw, "_", " ")
	return strings.ToUpper(label[:1]) + label[1:]
}
func (r *providerRows) number(label string, n *int64) {
	if n != nil {
		r.field(label, tokenCount(*n))
	}
}
func (r *providerRows) usage(id string, input, output, cached, written, contextLimit, maxOutput *int64, cost *float64) {
	r.number("Input tokens", input)
	r.number("Output tokens", output)
	cache := "Cached tokens"
	if id == "codex" {
		cache = "Cached in input"
	} else if id == "claude" {
		cache = "Cache reads"
	}
	r.number(cache, cached)
	r.number("Cache writes", written)
	r.number("Context limit", contextLimit)
	r.number("Max output", maxOutput)
	if cost != nil {
		r.field("Cost (USD)", costLabel(*cost))
	}
}

func includedMetric[T comparable](part, total *T) bool {
	return part == nil || total != nil && *part == *total
}

func includedModel(m agent.ModelUsage, d agent.Details) bool {
	return len(d.Models) == 1 && d.Model == m.Model &&
		includedMetric(m.InputTokens, d.InputTokens) && includedMetric(m.OutputTokens, d.OutputTokens) &&
		includedMetric(m.CachedTokens, d.CachedTokens) && includedMetric(m.CacheWriteTokens, d.CacheWriteTokens) &&
		includedMetric(m.ContextLimit, d.ContextLimit) && includedMetric(m.MaxOutputTokens, d.MaxOutputTokens) &&
		includedMetric(m.CostUSD, d.CostUSD)
}

func (r *providerRows) report(request *requestReport, older string) {
	d := request.details
	role := "Main Chat"
	if request.side {
		role = "Side pane"
	}
	r.section(role + " · " + string(request.state))
	r.field("Turn", older)
	r.field("Requested model", request.requested.model)
	model := d.Model
	if model == "" {
		model = "Not reported"
	}
	r.field("Reported model", model)
	r.field("Requested effort", request.requested.effort)
	r.field("Reported effort", reportLabel(d.Effort))
	if d.MessageUsage {
		r.field("Scope", "Message usage")
	}
	if d.InputTokens == nil && d.OutputTokens == nil && d.CachedTokens == nil && d.CacheWriteTokens == nil && d.ReasoningTokens == nil && d.CostUSD == nil && len(d.Models) == 0 {
		r.field("Usage", "Not reported")
	}
	r.usage(d.ProviderID, d.InputTokens, d.OutputTokens, d.CachedTokens, d.CacheWriteTokens, d.ContextLimit, d.MaxOutputTokens, d.CostUSD)
	r.number("Reasoning tokens", d.ReasoningTokens)
	if d.DurationMS != nil {
		r.field("Duration", elapsedLabel(*d.DurationMS))
	}
	if !request.started.IsZero() && (r.expanded || older != "") {
		r.field("Started", request.started.Format("2 Jan 15:04:05 MST"))
	}
	if r.expanded {
		r.diagnostics(d)
	}
	if !r.expanded && len(d.Models) > 1 {
		r.field("Breakdown", fmt.Sprintf("%d models", len(d.Models)))
	} else {
		r.modelUsage(role, d)
	}
	for _, limit := range d.RateLimits {
		r.rateLimit(role, limit)
	}
}

func (r *providerRows) diagnostics(d agent.Details) {
	if d.APIDurationMS != nil {
		r.field("API time", elapsedLabel(*d.APIDurationMS))
	}
	r.field("Reported version", d.Version)
	r.field("Permission mode", reportLabel(d.PermissionMode))
	r.field("Service tier", reportLabel(d.ServiceTier))
	r.field("Architecture", d.Architecture)
	r.field("Parameters", d.Parameters)
	r.field("Quantization", d.Quantization)
	r.number("Embedding size", d.EmbeddingLength)
	r.number("Turns", d.Turns)
	if d.ToolCalls > 0 {
		r.field("Tool calls", strconv.Itoa(d.ToolCalls))
	}
	r.field("Reported tools", strings.Join(d.Tools, ", "))
}

func (r *providerRows) modelUsage(role string, d agent.Details) {
	for _, model := range d.Models {
		if includedModel(model, d) {
			r.number("Web searches", model.WebSearches)
			continue
		}
		r.section(role + " · Model usage")
		r.field("Model", model.Model)
		r.usage(d.ProviderID, model.InputTokens, model.OutputTokens, model.CachedTokens, model.CacheWriteTokens, model.ContextLimit, model.MaxOutputTokens, model.CostUSD)
		r.number("Web searches", model.WebSearches)
	}
}

func (r *providerRows) rateLimit(role string, limit agent.RateLimit) {
	r.section(role + " · Rate limit")
	r.field("Window", reportLabel(limit.Type))
	r.field("Status", reportLabel(limit.Status))
	if r.expanded && !limit.ObservedAt.IsZero() {
		r.field("Reported", limit.ObservedAt.Format("2 Jan 15:04 MST"))
	}
	if limit.Utilization != nil {
		r.field("Used", strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", *limit.Utilization*100), "0"), ".")+"%")
	}
	if limit.ResetsAt != nil {
		r.field("Resets", time.Unix(*limit.ResetsAt, 0).Format("2 Jan 15:04 MST"))
	}
	if limit.UsingOverage != nil {
		label := "No"
		if *limit.UsingOverage {
			label = "Yes"
		}
		r.field("Overage", label)
	}
	if r.expanded {
		r.field("Overage status", reportLabel(limit.OverageStatus))
		if limit.OverageResetsAt != nil {
			r.field("Overage resets", time.Unix(*limit.OverageResetsAt, 0).Format("2 Jan 15:04 MST"))
		}
	}
}

func (w *workspace) providerConfig(r *providerRows, p agent.Provider) {
	model := w.configuredModel(p.ID)
	label := "Settings"
	if w.provider().ID == p.ID {
		label += " · Selected for Chat"
	}
	r.section(label)
	r.field("Configured model", model)
	if p.ID != "ollama" {
		r.field("Reasoning effort", w.prefs.effort(p.ID))
	}
	r.field("Chat edit policy", w.prefs.Mode)
	var access, replies string
	switch p.ID {
	case "codex":
		access, replies = "Read-only sandbox · web, plugins and MCP off", "JSON events · completed messages"
	case "claude":
		access, replies = "Read-only plan · Read, Glob, Grep", "Streaming JSON · partial messages"
	case "ollama":
		access, replies = "Local model · supplied context only", "Streaming text"
	}
	if !r.expanded {
		access, _, _ = strings.Cut(access, " · ")
	}
	r.field("CLI access", access)
	if p.Path != "" {
		r.field("CLI path", p.Path)
		version := w.inspector.versions[p.Path]
		if version == "" {
			version = "Not checked"
		}
		r.field("CLI version", version)
	}
	if !r.expanded {
		return
	}
	r.field("Replies", replies)
	r.field("Session", "Fresh CLI process per request")
	var mods []string
	for _, e := range w.mods.entries {
		if w.mods.forms[e.ID] != nil && e.CanShare(p.ID) {
			mods = append(mods, e.Name)
		}
	}
	if len(mods) == 0 {
		mods = append(mods, "None enabled")
	}
	r.field("Eligible Chat Mods", strings.Join(mods, ", "))
}

func (w *workspace) drawProviderDetails(p painter, box rect) {
	p.fill(box, p.Canvas)
	i := w.inspected()
	if i < 0 {
		return
	}
	a := w.agents[i]
	header := rect{box.x, box.y, box.w, 1}
	p.fill(header, p.Rail)
	heading := detailsMenu + " · " + a.Name
	if width(heading) > box.w-4 {
		heading = a.Name
	}
	p.line(header, 0, heading, p.Text, p.Rail, true)
	wide := box.w >= 106
	cell := box.w
	if wide {
		cell = (box.w - 1) / 2
	}
	r := providerRows{palette: p.palette, cols: cell - 4, expanded: w.inspector.expanded}
	r.requests(w.reports(a.ID), w.inspector.selected)
	w.providerConfig(&r, a)
	content := rect{box.x, box.y + 2, cell, box.h - 2}
	w.inspector.page = max(1, content.h-1)
	left, right := r.columns(wide)
	overflow := max(0, max(len(left.rows), len(right.rows))-content.h)
	w.scroll = min(w.scroll, overflow)
	left.draw(p, content, w.scroll)
	if wide {
		content.x += cell + 1
		right.draw(p, content, w.scroll)
	}
	if overflow > 0 {
		p.text(box.x+box.w-1, content.y+w.scroll*(content.h-1)/overflow, 1, "┃", p.Muted, p.Canvas, false)
	}
}
