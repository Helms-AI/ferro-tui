package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	tabRenameStart      = regexp.MustCompile(`(?i)^(?:please\s+)?rename\s+(?:(this)\s+)?tab\b`)
	componentRenameEdit = regexp.MustCompile(`^(?: +` + sectionTitlePattern + `)? +(?i:to) +` + sectionTitlePattern + `$`)
	errTabRename        = errors.New("Try “Rename tab Git dashboard to Git” or “Rename this tab to CI”")
)

func requestedTabRename(text string) (title, next string, matched bool, err error) {
	return requestedComponentRename(text, tabRenameStart, errTabRename)
}

var fieldRenameStart = regexp.MustCompile(`(?i)^(?:please\s+)?rename\s+(?:(this)\s+)?field\b`)
var errFieldRename = errors.New("Try “Rename field Owner to Reviewer” or “Rename this field to Lead”")

func requestedComponentRename(text string, prefix *regexp.Regexp, hint error) (title, next string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	start := prefix.FindStringSubmatch(text)
	if start == nil {
		return "", "", false, nil
	}
	selected := start[1] != ""
	edit := componentRenameEdit.FindStringSubmatch(text[len(start[0]):])
	if edit == nil || clean(text) != text || selected != (edit[1] == "") {
		return "", "", true, hint
	}
	var ok bool
	if edit[1] != "" {
		if title, ok = componentRenameTitle(edit[1]); !ok {
			return "", "", true, hint
		}
	}
	if next, ok = componentRenameTitle(edit[2]); !ok {
		return "", "", true, hint
	}
	return title, next, true, nil
}

// A second “to” is ambiguous unless the title is quoted.
func componentRenameTitle(raw string) (string, bool) {
	if !strings.HasPrefix(raw, `"`) && templateTo.MatchString(raw) {
		return "", false
	}
	return sectionTitle(raw)
}
