package studio

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

var missionStart = regexp.MustCompile(`(?i)^(?:please,? +)?plan +(?:a +)?mission(?:\s+using\s+workflow\b|\s+from\s+(?:[\pL-]+\s+)?tasks\b| +with\b| *:|$)`)
var missionHeader = regexp.MustCompile(`(?i)^(?:please,? +)?plan +(?:a +)?mission(?: +with +(.+))?$`)

var missionTasksMarker = regexp.MustCompile(`(?i)\s+from\s+(?:[\pL-]+\s+)?tasks\b`)
var missionTasksTarget = regexp.MustCompile(`(?i)^ +from +` + taskScopePattern + ` +tasks +on +` + sectionTitlePattern + ` *(:|\.?$)`)

const taskMissionObjective = "Use the attached tasks as the mission objective."
const workflowObjective = "Use the attached workflow brief as the mission objective."

const missionBrief = `Plan only. Do not execute tasks or edit files.
Return one Markdown checklist in dependency order. Use 3–12 unique, single-line tasks, each starting with "- [ ] " and a plain title of at most 80 bytes. Include verification and a clear stop condition. No nested lists or code fences.

Objective
`

// Reuse recipient parsing and the normal comparison editor. The objective
// is never reparsed as a named workflow, task or other context selector.
func parseMission(text string) (comparisonQuestion, bool, error) {
	text = strings.TrimSpace(text)
	if !missionStart.MatchString(text) {
		return comparisonQuestion{}, false, nil
	}
	header, goal, ok := strings.Cut(text, ":")
	var q comparisonQuestion
	workflow := workflowQuestionMarker.FindStringIndex(header)
	if tasks := missionTasksMarker.FindStringIndex(header); tasks != nil && (workflow == nil || tasks[0] < workflow[0]) {
		return taskMission(text, tasks[0])
	}
	if marker := workflow; marker != nil {
		source, valid := workflowSelector(header, marker[1])
		if !valid || ok && strings.TrimSpace(goal) == "" {
			return comparisonQuestion{}, true, errors.New("Try “Plan a mission using workflow Release plan”")
		}
		q.source = source
		header = header[:marker[0]]
		if !ok {
			goal = workflowObjective
		}
	}
	return missionWithGoal(header, goal, q)
}

func taskMission(text string, start int) (comparisonQuestion, bool, error) {
	target := missionTasksTarget.FindStringSubmatch(text[start:])
	correction := errors.New("Try “Plan a mission from open tasks on Desk: Include verification”")
	if target == nil || clean(text[:start+len(target[0])]) != text[:start+len(target[0])] {
		return comparisonQuestion{}, true, correction
	}
	board, valid := taskQuestionName(target[2])
	if !valid {
		return comparisonQuestion{}, true, correction
	}
	q := comparisonQuestion{source: board, scope: taskScopeFor(target[1])}

	goal := taskMissionObjective
	if target[3] == ":" {
		goal = text[start+len(target[0]):]
	}
	if strings.TrimSpace(goal) == "" {
		return comparisonQuestion{}, true, correction
	}
	return missionWithGoal(text[:start], goal, q)
}

func missionWithGoal(header, goal string, q comparisonQuestion) (comparisonQuestion, bool, error) {
	hint := errors.New("Try “Plan a mission with Codex and Claude Code: Add offline search”")
	parts := missionHeader.FindStringSubmatch(strings.TrimSpace(header))
	goal = strings.TrimSpace(goal)
	if parts == nil || goal == "" || clean(header) != header {
		return comparisonQuestion{}, true, hint
	}
	if utf8.RuneCountInString(goal)+len(missionBrief) > inputLimit {
		return comparisonQuestion{}, true, errors.New("Shorten the mission objective to fit the planning prompt")
	}
	if parts[1] != "" {
		names, _, matched, err := parseAgentQuestion("Ask " + parts[1] + ": plan")
		if !matched || err != nil {
			return comparisonQuestion{}, true, hint
		}
		q.names = names
	}
	q.question = missionBrief + goal
	return q, true, nil
}
