package runner

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Diagnostic carries a one-based compiler location.
type Diagnostic struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"col"`
	Message string `json:"message"`
}

// HasDiagnosticReport distinguishes completed compiler diagnostics from
// plain text, truncated output, cancellation and unsuccessful empty reports.
func (r Result) HasDiagnosticReport() bool {
	return r.interrupted == nil && r.Diagnostics != nil && (!r.Failed || len(r.Diagnostics) > 0)
}

// Discard malformed locations as a group. A partial list would hide errors.
// A path changed by redaction must never become a different navigation target.
func validated(items []Diagnostic) []Diagnostic {
	for i, d := range items {
		if d.Line < 1 || d.Column < 1 || d.Line > 1<<30 || d.Column > 1<<30 || d.File == "" || strings.Contains(d.File, "\n") || clean(d.File) != d.File {
			return nil
		}
		items[i].Message = clean(d.Message)
		if items[i].Message == "" {
			return nil
		}
	}
	return items
}

func inspectResult(cmd Command, raw []byte, failed bool) Result {
	var r inspection
	fallback := func() Result { return Result{Text: pretty(raw), Failed: failed} }
	if json.Unmarshal(raw, &r) != nil || r.Schema < 0 || r.Schema > 1 {
		return fallback()
	}
	if r.Files != nil {
		return Result{Text: fmt.Sprintf("%d Ferro files · %d lines", *r.Files, r.Lines), Failed: failed}
	}
	if r.Diagnostics == nil && r.Violations == nil {
		return fallback()
	}
	items := append(r.Diagnostics, r.Violations...)
	if len(items) == 0 {
		if failed {
			return fallback()
		}
		if cmd.Program == "ferro" && cmd.ID == "check" {
			if r.OK == nil || !*r.OK || r.Diagnostics == nil {
				return fallback()
			}
			return Result{Text: "Checks passed.", Diagnostics: r.Diagnostics}
		}
		return Result{Text: "Checks passed."}
	}
	result := Result{Failed: failed}
	if cmd.Program == "ferro" {
		result.Diagnostics = validated(items)
		if len(result.Diagnostics) == 0 {
			return fallback()
		}
	}
	var lines []string
	for _, d := range items {
		if d.Message == "" {
			return fallback()
		}
		lines = append(lines, fmt.Sprintf("%s:%d:%d  %s", d.File, d.Line, d.Column, d.Message))
	}
	result.Text = strings.Join(lines, "\n")
	return result
}

var compileHeader = regexp.MustCompile(`^ferro compile: ([0-9]+) error\(s\):$`)
var compileLine = regexp.MustCompile(`^(.+):([0-9]+):([0-9]+): error: (.+)$`)

// Build and Test emit the compiler's plain report on stderr. Requiring a
// complete, counted report keeps arbitrary test logs in the normal transcript.
func compileErrors(text string) []Diagnostic {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	header := compileHeader.FindStringSubmatch(lines[0])
	if header == nil {
		return nil
	}
	count, err := strconv.Atoi(header[1])
	if err != nil || count != len(lines)-1 || count == 0 {
		return nil
	}
	items := make([]Diagnostic, 0, count)
	for _, line := range lines[1:] {
		m := compileLine.FindStringSubmatch(line)
		if m == nil {
			return nil
		}
		ln, err := strconv.Atoi(m[2])
		if err != nil {
			return nil
		}
		col, err := strconv.Atoi(m[3])
		if err != nil {
			return nil
		}
		items = append(items, Diagnostic{File: m[1], Line: ln, Column: col, Message: m[4]})
	}
	return validated(items)
}
