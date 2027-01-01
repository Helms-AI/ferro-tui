package studio

import (
	"errors"
	"regexp"
	"strings"
)

type dashboardTabSource uint8

const (
	bundledTab dashboardTabSource = iota
	savedTab
	packTab
)

var (
	tabAddStart = regexp.MustCompile(`(?i)^(?:please\s+)?add\b(?:\s+(saved\s+dashboard|pack\s+template)\b)?`)
	tabMarker   = regexp.MustCompile(`(?i)\s+as\s+a\s+tab\b`)
	tabTarget   = regexp.MustCompile(`(?i)^ +` + sectionTitlePattern + ` +as +a +tab\.?$`)
)

func requestedDashboardTab(text string) (source dashboardTabSource, title string, matched bool, err error) {
	text = strings.TrimSpace(text)
	prefix := tabAddStart.FindStringSubmatch(text)
	if prefix == nil {
		return bundledTab, "", false, nil
	}
	args := text[len(prefix[0]):]
	if !tabMarker.MatchString(args) || packSectionTarget.MatchString(args) {
		return bundledTab, "", false, nil
	}
	switch {
	case strings.HasPrefix(strings.ToLower(prefix[1]), "saved"):
		source = savedTab
	case prefix[1] != "":
		source = packTab
	default:
		source = bundledTab
	}
	if match := tabTarget.FindStringSubmatch(args); match != nil && clean(text) == text {
		if title, ok := sectionTitle(match[1]); ok {
			return source, title, true, nil
		}
	}
	return source, "", true, errors.New("Try “Add Agent monitor as a tab”")
}
