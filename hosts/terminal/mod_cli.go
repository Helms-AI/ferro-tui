package main

import (
	"errors"
	"io"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Validation failures have already produced the requested report on stdout.
var errInvalidWorkflow = errors.New("Workflow template validation failed")
var errInvalidPack = errors.New("Dashboard pack validation failed")
var errInvalidManifest = errors.New("Mod manifest validation failed")

func (app cli) modCommand(args []string) error {
	jsonMode := len(args) > 0 && args[len(args)-1] == "--json"
	if jsonMode {
		args = args[:len(args)-1]
	}
	fileArg := len(args) == 2 && args[1] != "" && !strings.HasPrefix(args[1], "-")
	switch {
	case len(args) == 1 && args[0] == "starter-guide":
		return writeStarterGuide(app.out, jsonMode)
	case fileArg && args[0] == "starter-guide":
		return writeStarterPreview(app.out, args[1], jsonMode)
	case len(args) == 1 && args[0] == "dashboard-starters":
		return writeDashboardStarters(app.out, jsonMode)
	case len(args) == 1 && args[0] == "starters":
		return writeWorkflowStarters(app.out, jsonMode)
	case len(args) == 1 && args[0] == "contributions":
		return writeContributions(app.out, jsonMode)
	case len(args) == 1 && args[0] == "contracts":
		return writeModContracts(app.out, jsonMode)
	case len(args) == 1 && args[0] == "capabilities":
		return writeModCapabilities(app.out, jsonMode)
	case len(args) == 1 && args[0] == "task-capabilities":
		return writeTaskCapabilities(app.out, jsonMode)
	case len(args) == 1 && args[0] == "theme-capabilities":
		return writeThemeCapabilities(app.out, jsonMode)
	case len(args) == 1 && args[0] == "form-capabilities":
		return writeFormCapabilities(app.out, jsonMode)
	case len(args) == 1 && args[0] == "pack-capabilities":
		return writePackCapabilities(app.out, jsonMode)
	case len(args) == 1 && args[0] == "pane-capabilities":
		return writePaneCapabilities(app.out, jsonMode)
	case len(args) == 1 && args[0] == "workflow-capabilities":
		return writeWorkflowCapabilities(app.out, jsonMode)
	case fileArg && args[0] == "check-workflow":
		return checkFile(app.out, args[1], jsonMode, mod.CheckWorkflowTemplate, writeWorkflowCheck, errInvalidWorkflow)
	case fileArg && args[0] == "check-pack":
		return checkFile(app.out, args[1], jsonMode, mod.CheckDashboardPack, writePackCheck, errInvalidPack)
	case fileArg && args[0] == "check":
		return checkFile(app.out, args[1], jsonMode, mod.CheckManifest, writeModCheck, errInvalidManifest)
	default:
		return errors.New("use mod capabilities, mod task-capabilities, mod theme-capabilities, mod form-capabilities, mod pane-capabilities, mod pack-capabilities, mod workflow-capabilities, mod contracts, mod starters, mod dashboard-starters, mod starter-guide [ID], mod contributions, mod check-workflow FILE, mod check-pack FILE or mod check FILE, optionally followed by --json")
	}
}

func checkFile[T mod.WorkflowTemplateCheck | mod.DashboardPackCheck | mod.ManifestCheck](out io.Writer, path string, jsonMode bool, check func(string) (T, error), write func(io.Writer, T, bool) error, invalid error) error {
	result, err := check(path)
	if outputErr := write(out, result, jsonMode); outputErr != nil {
		return outputErr
	}
	if err != nil {
		return invalid
	}
	return nil
}
