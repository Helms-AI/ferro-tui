package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var buttonEdit = regexp.MustCompile(`^(?:please )?(add|remove) (?:(?:a|the) )?(.*\bbuttons?\b.*)$`)

// Keep an explicit button request local even if its action is unknown.
// Bare action names can refer to metrics and must not add executable controls.
func requestedButtonEdit(text string) (id mod.DashboardActionID, remove, matched bool, err error) {
	normalized := strings.TrimSuffix(strings.ToLower(strings.Join(strings.Fields(text), " ")), ".")
	match := buttonEdit.FindStringSubmatch(normalized)
	if match == nil {
		return "", false, false, nil
	}
	name, complete := strings.CutSuffix(match[2], " button")
	actions := mod.DashboardCapabilities().Actions
	if complete && clean(text) == text {
		for _, action := range actions {
			candidate := mod.DashboardActionID(action)
			label, ok := mod.DashboardActionLabel(candidate)
			if ok && (name == action || strings.EqualFold(name, label)) {
				return candidate, match[1] == "remove", true, nil
			}
		}
	}
	return "", false, true, errors.New("Choose one button · " + strings.Join(actions, ", "))
}
