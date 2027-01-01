package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	statusEditStart = regexp.MustCompile(`(?i)^(?:please\s+)?(?:edit|customize)\s+(?:(my|the)\s+)?(current\s+)?status\s+(pane\s+)?form\b`)
	statusEditExtra = regexp.MustCompile(`(?i)^(?:[;,:!?&|]|\.\s|(?:and|then|or|also|before|after|with)\b)`)
)

func parseStatusEdit(text string) (matched bool, err error) {
	text = strings.TrimSuffix(strings.TrimSpace(text), ".")
	prefix := statusEditStart.FindStringSubmatch(text)
	if prefix == nil {
		return false, nil
	}
	if prefix[0] == text && clean(text) == text {
		return true, nil
	}

	// A bare "status form" can also describe application code. Only hold
	// extra instructions when the request clearly targets the bound form.
	rest := text[len(prefix[0]):]
	explicit := strings.EqualFold(prefix[1], "my") || prefix[2] != "" || prefix[3] != ""
	if !explicit && clean(text) == text && !statusEditExtra.MatchString(strings.TrimLeft(rest, " ")) {
		return false, nil
	}
	return true, errors.New("Try “Edit my Status form”")
}
