package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	tabRenameStart = regexp.MustCompile(`(?i)^(?:please\s+)?rename\s+(?:(this)\s+)?tab\b`)
	tabRenameEdit  = regexp.MustCompile(`^(?: +` + sectionTitlePattern + `)? +(?i:to) +` + sectionTitlePattern + `$`)
	errTabRename   = errors.New("Try “Rename tab Git dashboard to Git” or “Rename this tab to CI”")
)

func requestedTabRename(text string) (title, next string, matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	start := tabRenameStart.FindStringSubmatch(text)
	if start == nil {
		return "", "", false, nil
	}
	selected := start[1] != ""
	edit := tabRenameEdit.FindStringSubmatch(text[len(start[0]):])
	if edit == nil || clean(text) != text || selected != (edit[1] == "") {
		return "", "", true, errTabRename
	}
	var ok bool
	if edit[1] != "" {
		if title, ok = tabRenameTitle(edit[1]); !ok {
			return "", "", true, errTabRename
		}
	}
	if next, ok = tabRenameTitle(edit[2]); !ok {
		return "", "", true, errTabRename
	}
	return title, next, true, nil
}

// A second “to” is ambiguous unless the title is quoted.
func tabRenameTitle(raw string) (string, bool) {
	if !strings.HasPrefix(raw, `"`) && templateTo.MatchString(raw) {
		return "", false
	}
	return sectionTitle(raw)
}
