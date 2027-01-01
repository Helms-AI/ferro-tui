package main

import (
	"errors"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

// Validation failures have already produced the requested report on stdout.
var errInvalidPack = errors.New("Dashboard pack validation failed")
var errInvalidManifest = errors.New("Mod manifest validation failed")

func (app cli) modCommand(args []string) error {
	jsonMode := len(args) > 0 && args[len(args)-1] == "--json"
	if jsonMode {
		args = args[:len(args)-1]
	}
	fileArg := len(args) == 2 && args[1] != "" && !strings.HasPrefix(args[1], "-")
	switch {
	case len(args) == 1 && args[0] == "capabilities":
		return writeModCapabilities(app.out, jsonMode)
	case len(args) == 1 && args[0] == "form-capabilities":
		return writeFormCapabilities(app.out, jsonMode)
	case len(args) == 1 && args[0] == "pack-capabilities":
		return writePackCapabilities(app.out, jsonMode)
	case len(args) == 1 && args[0] == "pane-capabilities":
		return writePaneCapabilities(app.out, jsonMode)
	case fileArg && args[0] == "check-pack":
		result, err := mod.CheckDashboardPack(args[1])
		if outputErr := writePackCheck(app.out, result, jsonMode); outputErr != nil {
			return outputErr
		}
		if err != nil {
			return errInvalidPack
		}
		return nil
	case fileArg && args[0] == "check":
		result, err := mod.CheckManifest(args[1])
		if outputErr := writeModCheck(app.out, result, jsonMode); outputErr != nil {
			return outputErr
		}
		if err != nil {
			return errInvalidManifest
		}
		return nil
	default:
		return errors.New("use mod capabilities, mod form-capabilities, mod pane-capabilities, mod pack-capabilities, mod check-pack FILE or mod check FILE, optionally followed by --json")
	}
}
