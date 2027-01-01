package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func writeModCapabilities(out io.Writer, jsonMode bool) error {
	c := mod.DashboardCapabilities()
	if jsonMode {
		return json.NewEncoder(out).Encode(c)
	}
	_, err := fmt.Fprintf(out, `Dashboard schema %d
Components  %s
Bindings    %s
Actions     %s
Limits      Up to %d components · maximum depth %d
`, c.SchemaVersion, strings.Join(c.Components, ", "), strings.Join(c.Bindings, ", "), strings.Join(c.Actions, ", "), c.MaxComponents, c.MaxDepth)
	return err
}

func writeModCheck(out io.Writer, check mod.ManifestCheck, jsonMode bool) error {
	if jsonMode {
		return json.NewEncoder(out).Encode(check)
	}
	if !check.Valid {
		_, err := fmt.Fprintf(out, "Static check failed\n%s\n", check.Issue)
		return err
	}
	if check.ComponentCount > 0 {
		_, err := fmt.Fprintf(out, "Static check passed · Dashboard schema %d\nComponents  %d\nCommands    %d\n", check.SchemaVersion, check.ComponentCount, check.CommandCount)
		return err
	}
	_, err := fmt.Fprintf(out, "Static check passed · Mod schema %d\nFields    %d\nCommands  %d\n", check.SchemaVersion, check.FieldCount, check.CommandCount)
	return err
}
