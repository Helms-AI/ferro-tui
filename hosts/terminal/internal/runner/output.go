package runner

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

type status struct {
	OK      *bool
	Error   json.RawMessage
	Message string
	Hint    string
}
type inspection struct {
	Schema      int `json:"schema_version"`
	OK          *bool
	Diagnostics []Diagnostic
	Violations  []Diagnostic
	Files       *int `json:"ferro_files"`
	Lines       int  `json:"total_loc"`
}
type adapter struct{ Mode string }
type agent struct {
	Display  string `json:"display_name"`
	Detected bool
	ACP      adapter
}
type discovery struct {
	Harnesses []agent
	Ready     []agent `json:"acp_ready"`
}
type card struct{ Title, Summary, Body, Text, Content string }
type memories struct{ Cards, Results []card }
type agentTurn struct {
	Text string `json:"combined_text"`
}
type diskChild struct {
	Name string
	Size string `json:"size_label"`
}
type diskReport struct {
	Total    string `json:"total_label"`
	Partial  bool
	Children []diskChild
}
type textContent struct{ Text string }
type toolResult struct {
	IsError bool
	Content []textContent
}
type toolReply struct{ Result toolResult }
type contrast struct {
	ID     string
	Text   int `json:"text_on_canvas_x100"`
	Accent int `json:"accent_btn_x100"`
}
type design struct {
	Name       string
	Theme      string `json:"default_theme"`
	Tokens     int    `json:"tokens_count"`
	Components int    `json:"components_count"`
	Passed     *bool  `json:"all_passed"`
	Palettes   []contrast
}
type desktopState struct{ Permissions map[string]bool }
type desktopReply struct{ Data desktopState }

func displayName(key string) string {
	r, n := utf8.DecodeRuneInString(key)
	if n == 0 {
		return ""
	}
	return string(unicode.ToUpper(r)) + strings.NewReplacer("-", " ", "_", " ").Replace(key[n:])
}

// A canceled or truncated command can leave the stream in the middle of an
// env object. Never treat an incomplete document as unstructured log text.
// Ordinary progress prefixes such as "[1/2]" are not JSON.
func logText(raw []byte) (text string, complete bool) {
	data := bytes.TrimSpace(raw)
	if len(data) > 0 && (data[0] == '{' || data[0] == '[') {
		if json.Valid(data) {
			return pretty(data), true
		}
		var value json.RawMessage
		if err := json.NewDecoder(bytes.NewReader(data)).Decode(&value); errors.Is(err, io.ErrUnexpectedEOF) {
			return "[incomplete JSON withheld]", false
		}
	}
	return string(data), true
}

func format(cmd Command, raw []byte) Result {
	if !json.Valid(raw) {
		if cmd.ID == "usage" && cmd.Risk != "private" {
			return Result{Text: "Disk service did not return a valid response.", Failed: true}
		}
		if architectTools[cmd.ID] != "" && cmd.Risk != "private" {
			return Result{Text: noArchitectReport, Failed: true}
		}
		text, _ := logText(raw)
		return Result{Text: text}
	}
	var state status
	_ = json.Unmarshal(raw, &state)
	failed := state.OK != nil && !*state.OK || len(state.Error) > 0 && string(state.Error) != "null" && string(state.Error) != "false" && string(state.Error) != `""`
	if failed {
		var detail status
		if json.Unmarshal(state.Error, &detail) != nil {
			_ = json.Unmarshal(state.Error, &detail.Message)
		}
		if message := join(detail.Message, detail.Hint); message != "" {
			return Result{Text: message, Failed: true}
		}
		if message := join(state.Message, state.Hint); message != "" {
			return Result{Text: message, Failed: true}
		}
	}

	if cmd.Risk != "private" {
		if cmd.ID == "usage" {
			return formatDisk(raw)
		}
		if architectTools[cmd.ID] != "" {
			return formatArchitect(cmd, raw)
		}
		if cmd.Program == "ferro" {
			return inspectResult(cmd, raw, failed)
		}
		if message := summary(cmd.Program, raw); message != "" {
			return Result{Text: message, Failed: failed}
		}
	}
	return Result{Text: pretty(raw), Failed: failed}
}

func summary(program string, raw []byte) string {
	var lines []string
	switch program {
	case "ferro-harness-detect":
		var r discovery
		if json.Unmarshal(raw, &r) != nil || (r.Harnesses == nil && r.Ready == nil) {
			return ""
		}
		list := r.Harnesses
		if r.Ready != nil {
			list = r.Ready
		}
		for _, a := range list {
			if !a.Detected && r.Ready == nil {
				continue
			}
			mode := "No adapter"
			switch a.ACP.Mode {
			case "acp_native":
				mode = "ACP"
			case "cli_json":
				mode = "CLI"
			}
			lines = append(lines, a.Display+"  ·  "+mode)
		}
		if len(lines) == 0 {
			return "No matching agents detected."
		}
	case "ferro-memories":
		var r memories
		if json.Unmarshal(raw, &r) != nil || (r.Cards == nil && r.Results == nil) {
			return ""
		}
		for _, item := range append(r.Cards, r.Results...) {
			body := ""
			for _, v := range []string{item.Summary, item.Text, item.Body, item.Content} {
				if v != "" {
					body = v
					break
				}
			}
			if item.Title == "" && body == "" {
				return ""
			}
			lines = append(lines, join(item.Title, body))
		}
		if len(lines) == 0 {
			return "No matching memories."
		}
		return strings.Join(lines, "\n\n")
	case "ferro-designer":
		var r design
		if json.Unmarshal(raw, &r) != nil {
			return ""
		}
		if r.Passed != nil && len(r.Palettes) > 0 {
			verdict := "Contrast checks passed."
			if !*r.Passed {
				verdict = "Contrast checks failed."
			}
			lines = append(lines, verdict, "")
			for _, p := range r.Palettes {
				lines = append(lines, fmt.Sprintf("%s  ·  text %.2f:1  ·  button %.2f:1", displayName(p.ID), float64(p.Text)/100, float64(p.Accent)/100))
			}
		} else if r.Name != "" && r.Theme != "" {
			return fmt.Sprintf("%s  ·  %s theme\n%d tokens  ·  %d components", r.Name, displayName(r.Theme), r.Tokens, r.Components)
		}
	case "ferro-desktop":
		var r desktopReply
		if json.Unmarshal(raw, &r) != nil {
			return ""
		}
		for name, granted := range r.Data.Permissions {
			value := "Denied"
			if granted {
				value = "Allowed"
			}
			lines = append(lines, displayName(name)+"  ·  "+value)
		}
		slices.Sort(lines)
	case "ferro-acp":
		var turn agentTurn
		if json.Unmarshal(raw, &turn) == nil {
			return turn.Text
		}
	}
	return strings.Join(lines, "\n")
}

func formatDisk(raw []byte) Result {
	var reply toolReply
	var report diskReport
	if json.Unmarshal(raw, &reply) != nil || len(reply.Result.Content) == 0 {
		return Result{Failed: true, Text: "Disk service returned no report."}
	}
	text := reply.Result.Content[0].Text
	if reply.Result.IsError {
		return Result{Failed: true, Text: text}
	}
	if json.Unmarshal([]byte(text), &report) != nil || report.Total == "" {
		return Result{Text: "Invalid disk usage report.", Failed: true}
	}
	title := "Project size  " + report.Total
	if report.Partial {
		title += "  (partial scan)"
	}
	lines := []string{title, ""}
	for _, entry := range report.Children {
		lines = append(lines, fmt.Sprintf("%10s  %s", entry.Size, entry.Name))
	}
	return Result{Text: strings.Join(lines, "\n")}
}

const noArchitectReport = "Ferro Architect did not return a valid report."

func formatArchitect(cmd Command, raw []byte) Result {
	var reply toolReply
	if json.Unmarshal(raw, &reply) != nil || len(reply.Result.Content) == 0 {
		return Result{Text: noArchitectReport, Failed: true}
	}
	text := reply.Result.Content[0].Text
	var state status
	if json.Unmarshal([]byte(text), &state) != nil {
		// A refusal is a sentence. A report with problems is JSON, and also marked as an error.
		if reply.Result.IsError {
			return Result{Text: text, Failed: true}
		}
		return Result{Text: noArchitectReport, Failed: true}
	}
	return inspectResult(cmd, []byte(text), reply.Result.IsError || state.OK == nil || !*state.OK)
}

// Bound nesting before adding indentation, which otherwise magnifies deeply nested input.
func pretty(raw []byte) string {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var safe bytes.Buffer
	var prev int64
	for depth := 0; ; {
		token, err := dec.Token()
		if err != nil {
			break
		}
		if name, ok := token.(string); ok && sensitiveKey.MatchString(name) {
			offset := dec.InputOffset()
			if bytes.HasPrefix(bytes.TrimLeft(raw[offset:], " \t\r\n"), []byte(":")) {
				var ignored json.RawMessage
				if dec.Decode(&ignored) != nil {
					return "Invalid JSON response."
				}
				safe.Write(raw[prev:offset])
				safe.WriteString(`: "[redacted]"`)
				prev = dec.InputOffset()
			}
		}
		switch token {
		case json.Delim('['), json.Delim('{'):
			depth++
		case json.Delim(']'), json.Delim('}'):
			depth--
		}
		if depth > 24 {
			return "JSON response exceeds the display depth limit."
		}
	}
	safe.Write(raw[prev:])
	var buf bytes.Buffer
	if json.Indent(&buf, safe.Bytes(), "", "  ") != nil {
		return "Invalid JSON response."
	}
	return buf.String()
}

var (
	sensitiveKey     = regexp.MustCompile(`(?i)(?:^env$|authorization|cookie|password|passwd|secret|api[-_ ]?key|private[-_ ]?key|token)$`)
	terminalSequence = regexp.MustCompile("\x1b(?:\\][^\x07\x1b]*(?:\x07|\x1b\\\\|$)|\\[[0-?]*[ -/]*[@-~]|[@-_])")
	privateKey       = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?(?:-----END [A-Z0-9 ]*PRIVATE KEY-----|$)`)
	token            = regexp.MustCompile(`(?i)\b(?:gh[pousr]_|github_pat_|sk-|xox[baprs]-|AKIA|ASIA|eyJ)[A-Za-z0-9_./+=-]{12,}`)
	credential       = regexp.MustCompile(`(?i)((?:authorization|cookie|password|passwd|secret|api[-_ ]?key|private[-_ ]?key|token)["']?\s*[:=]\s*|bearer\s+)[^\n]*`)
)

func clean(s string) string {
	s = terminalSequence.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if r == '\t' {
			return ' '
		}
		if r != '\n' && (unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)) {
			return -1
		}
		return r
	}, s)
	s = privateKey.ReplaceAllString(s, "[redacted]")
	s = credential.ReplaceAllString(s, "${1}[redacted]")
	s = token.ReplaceAllString(s, "[redacted]")
	if len(s) > streamLimit {
		s = strings.ToValidUTF8(s[:streamLimit], "") + "\n[output truncated]"
	}
	return strings.TrimSpace(s)
}
