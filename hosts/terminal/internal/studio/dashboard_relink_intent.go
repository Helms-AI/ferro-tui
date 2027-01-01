package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var workflowRelinkStart = regexp.MustCompile(`(?i)^(?:please\s+)?replace\s+workflow\s+link(?:\s+|[:;,!?]|$)`)

func requestedWorkflowRelink(text string) (from, to mod.DestinationID, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := workflowRelinkStart.FindString(text)
	if prefix == "" {
		return "", "", false, nil
	}
	args := strings.Fields(text[len(prefix):])
	if strings.HasSuffix(prefix, " ") && clean(text) == text && len(args) == 3 && strings.EqualFold(args[1], "with") {
		from = mod.DestinationID("workflow:" + args[0])
		to = mod.DestinationID("workflow:" + args[2])
		_, validFrom := mod.WorkflowTarget(from)
		_, validTo := mod.WorkflowTarget(to)
		if validFrom && validTo {
			return from, to, true, nil
		}
	}
	return "", "", true, errors.New("Use exact workflow IDs · try “Replace workflow link old-gate with release-gate”")
}
