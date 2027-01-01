package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var (
	modRelinkStart     = regexp.MustCompile(`(?i)^(?:please\s+)?replace\s+(workflow|dashboard)\s+link(?:\s+|[:;,!?]|$)`)
	errWorkflowRelink  = errors.New("Use exact workflow IDs · try “Replace workflow link old-gate with release-gate”")
	errDashboardRelink = errors.New("Use exact dashboard IDs · try “Replace dashboard link old-gate with project-explorer”")
)

func requestedModRelink(text string) (from, to mod.DestinationID, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	start := modRelinkStart.FindStringSubmatch(text)
	if start == nil {
		return "", "", false, nil
	}
	prefix := strings.ToLower(start[1]) + ":"
	validate, hint := mod.WorkflowTarget, errWorkflowRelink
	if prefix == "dashboard:" {
		validate, hint = mod.DashboardTarget, errDashboardRelink
	}
	args := strings.Fields(text[len(start[0]):])
	if strings.HasSuffix(start[0], " ") && clean(text) == text && len(args) == 3 && strings.EqualFold(args[1], "with") {
		from = mod.DestinationID(prefix + args[0])
		to = mod.DestinationID(prefix + args[2])
		_, validFrom := validate(from)
		_, validTo := validate(to)
		if validFrom && validTo {
			return from, to, true, nil
		}
	}
	return "", "", true, hint
}
