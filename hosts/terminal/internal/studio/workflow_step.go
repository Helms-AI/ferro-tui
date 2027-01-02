package studio

import (
	"errors"
	"regexp"
	"strings"
)

const workflowStepPrefix = `(?i)^(?:please +)?add +(saved +workflow|workflow +template)\b`

var workflowStepStart = regexp.MustCompile(workflowStepPrefix)
var workflowStepTarget = regexp.MustCompile(workflowStepPrefix + ` +` + sectionTitlePattern + ` +as +a +step( +reusing +matching +fields)?\.?$`)

func (w *workspace) addWorkflowStep(text string) (bool, error) {
	raw := strings.TrimSpace(text)
	if !workflowStepStart.MatchString(raw) {
		return false, nil
	}
	if w.mods.builder.preview.entry.SchemaVersion != formSchema {
		return true, errors.New("Open a workflow preview first")
	}
	match := workflowStepTarget.FindStringSubmatch(raw)
	hint := errors.New("Try “Add saved workflow Daily as a step”")
	if match == nil || clean(text) != text {
		return true, hint
	}
	name, ok := sectionTitle(match[2])
	if !ok {
		return true, hint
	}
	load := bundledWorkflowPreview
	if strings.HasPrefix(strings.ToLower(match[1]), "saved") {
		load = w.savedWorkflowPreview
	}
	source, err := load(name)
	if err != nil {
		return true, err
	}
	if match[3] != "" {
		return true, w.mods.builder.history.AppendSharedWorkflowStep(source)
	}
	return true, w.mods.builder.history.AppendWorkflowStep(source)
}
