package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var errThemeLink = errors.New("Choose a built-in theme · try “Add a link to theme Cobalt”")
var destinationEdit = regexp.MustCompile(`(?i)^(?:please )?(add|remove) (?:(?:a|the) )?link(?: to(?: (.*))?)?$`)

// Require an explicit link so that "Paused Mods" can still name a metric.
// Only a complete host label resolves, never a prefix of a compound request.
func requestedDestinationEdit(text string) (id mod.DestinationID, remove, matched bool, err error) {
	normalized := strings.TrimSuffix(strings.Join(strings.Fields(text), " "), ".")
	match := destinationEdit.FindStringSubmatch(normalized)
	if match == nil {
		return "", false, false, nil
	}
	// Only the destination kind ignores case. Keep the exact ID even if
	// the destination has not been installed in this workspace yet.
	kind, target, _ := strings.Cut(match[2], " ")
	switch strings.ToLower(kind) {
	case "theme":
		if clean(text) == text && !strings.ContainsAny(text, "\r\n") {
			for _, theme := range mod.ThemeCapabilities().Themes {
				if target == string(theme.ID) || strings.EqualFold(target, theme.Name) {
					return mod.DestinationID("theme:" + theme.ID), strings.EqualFold(match[1], "remove"), true, nil
				}
			}
		}
		return "", false, true, errThemeLink
	case "dashboard":
		candidate := mod.DestinationID("dashboard:" + target)
		if _, ok := mod.DashboardTarget(candidate); ok && clean(text) == text {
			return candidate, strings.EqualFold(match[1], "remove"), true, nil
		}
		return "", false, true, errors.New("Use the exact dashboard ID · try “Add a link to dashboard project-explorer”")
	case "workflow":
		candidate := mod.DestinationID("workflow:" + target)
		if _, ok := mod.WorkflowTarget(candidate); ok && clean(text) == text {
			return candidate, strings.EqualFold(match[1], "remove"), true, nil
		}
		return "", false, true, errors.New("Use the exact workflow ID · try “Add a link to workflow release-gate”")
	}
	var labels []string
	for _, value := range mod.DashboardCapabilities().Destinations {
		candidate := mod.DestinationID(value)
		label, ok := mod.DestinationLabel(candidate)
		if !ok {
			continue
		}
		if strings.EqualFold(label, match[2]) && clean(text) == text {
			return candidate, strings.EqualFold(match[1], "remove"), true, nil
		}
		labels = append(labels, label)
	}
	return "", false, true, errors.New("Link to " + strings.Join(labels, " or "))
}
