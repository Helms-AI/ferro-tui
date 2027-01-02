package studio

import (
	"errors"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

var tabComponentTarget = regexp.MustCompile(`(?i)\s+to\s+(?:(this)\s+)?tab\b`)

// Split at the tab destination, not the first “to” in a navigation link.
// A quoted template name can itself mention a tab.
func requestedTabComponent(text string) (title string, component mod.Component, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := tabAddStart.FindString(text)
	target := tabComponentTarget.FindStringSubmatchIndex(text)
	if prefix == "" || target == nil || tabTarget.MatchString(text[len(prefix):]) || packSectionTarget.MatchString(text[len(prefix):]) {
		return "", mod.Component{}, false, nil
	}
	hint := errors.New("Try “Add the file count to this tab” or “Add a build button to tab Checks”")
	title, ok := tabDestinationTitle(text, target)
	if !ok {
		return "", mod.Component{}, true, hint
	}
	request := text[:target[0]]
	if binding, ok := requestedDashboardMetric(request); ok {
		return title, mod.Component{Kind: "metric", Binding: binding}, true, nil
	}
	if id, _, ok, err := requestedDestinationEdit(request); ok && err == nil {
		return title, mod.Component{Kind: "navigate", Value: string(id)}, true, nil
	}
	if id, _, ok, err := requestedButtonEdit(request); ok && err == nil {
		return title, mod.Component{Kind: "button", Action: string(id)}, true, nil
	}
	return "", mod.Component{}, true, hint
}

func tabDestinationTitle(text string, target []int) (title string, valid bool) {
	raw := text[target[1]:]
	if clean(text) != text {
		return "", false
	}
	if target[2] >= 0 {
		if raw != "" {
			return "", false
		}
	} else {
		name := tabMoveTitle.FindStringSubmatch(raw)
		if name == nil || !strings.HasPrefix(name[1], `"`) && tabComponentTarget.MatchString(raw) {
			return "", false
		}
		var ok bool
		title, ok = sectionTitle(name[1])
		if !ok {
			return "", false
		}
	}
	return title, true
}
