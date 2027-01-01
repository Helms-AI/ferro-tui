package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var fieldListStart = regexp.MustCompile(`(?i)^(?:please\s+)?add\s+(fields?)\b`)
var fieldSource = regexp.MustCompile(`(?i)\s+from\s+(?:saved\s+)?workflow\b`)
var workflowFieldsStart = regexp.MustCompile(`(?i)^from\s+(?:saved\s+)?workflow(?:\s+|[:;,!?]|$)`)

func (w *workspace) addWorkflowFields(text string) (bool, error) {
	text = strings.TrimSpace(text)
	start := fieldListStart.FindStringSubmatch(text)
	if start == nil {
		return false, nil
	}
	sources := fieldSource.FindAllStringIndex(text, 2)
	if len(sources) == 0 {
		return false, nil
	}
	hint := errors.New("Try “Add fields Status and Notes from workflow Daily”")
	if len(sources) != 1 || clean(text) != text || strings.ContainsAny(text, "\r\n") {
		return true, hint
	}
	split := sources[0][0]
	name, _, err := namedModRequest(text[split:], workflowFieldsStart, "Add fields from workflow Daily")
	if err != nil || name == "" {
		return true, hint
	}
	raw := strings.TrimSpace(text[len(start[0]):split])
	var labels []string
	if raw != "" {
		labels = compositionSeparator.Split(raw, mod.FormCapabilities().MaxFields+1)
		for _, v := range labels {
			if !repairModName.MatchString(v) || fieldClause.MatchString(v) || workflowClause.MatchString(v) {
				return true, hint
			}
		}
	}
	if strings.EqualFold(start[1], "field") && len(labels) != 1 {
		return true, hint
	}
	e, err := w.verifiedWorkflowSource(name)
	if err != nil {
		return true, err
	}
	d := &w.mods.builder.history
	if len(labels) == 0 {
		return true, d.AddWorkflowFields(*e)
	}
	return true, d.AddSelectedWorkflowFields(*e, labels)
}
