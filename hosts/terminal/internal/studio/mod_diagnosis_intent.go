package studio

import (
	"errors"
	"regexp"
	"strings"
)

var (
	diagnoseModStart   = regexp.MustCompile(`(?i)^(?:please\s+)?diagnose\s+mod(?:\s+|[:;,!?]|$)`)
	modWorkingQuestion = regexp.MustCompile(`(?is)^(?:why\s+isn['’]t|is)\s+mod(?:\s+(.*?))?\s+working[?.]?$`)
	modPausedQuestion  = regexp.MustCompile(`(?is)^why\s+is\s+mod(?:\s+(.*?))?\s+(?:disabled|paused)[?.]?$`)
)

func parseModDiagnosis(text string) (name string, matched bool, err error) {
	text = strings.TrimSpace(text)
	for _, question := range []*regexp.Regexp{modWorkingQuestion, modPausedQuestion} {
		match := question.FindStringSubmatch(text)
		if match == nil {
			continue
		}
		name = strings.TrimSpace(match[1])
		if len(name) > 80 || clean(text) != text || !repairModName.MatchString(name) || repairModContinuation.MatchString(name) {
			return "", true, errors.New("Try “Diagnose Mod Release gate”")
		}
		return name, true, nil
	}
	return namedModRequest(text, diagnoseModStart, "Diagnose Mod Release gate")
}
