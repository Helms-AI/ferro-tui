package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
)

func writeWorkflowStarters(out io.Writer, jsonMode bool) error {
	catalog := mod.WorkflowStarters()
	if jsonMode {
		return json.NewEncoder(out).Encode(catalog)
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "Workflow starters v%d · Form schema %d\n", catalog.Version, catalog.FormSchema)
	for _, starter := range catalog.Starters {
		fmt.Fprintf(&summary, "\n%s (%s) · %s\n  %s\n", starter.Title, starter.ID, starter.Detail, starter.Prompt)
	}
	_, err := io.WriteString(out, summary.String())
	return err
}

func writeDashboardStarters(out io.Writer, jsonMode bool) error {
	catalog, err := mod.DashboardStarters()
	if err != nil {
		return err
	}
	if jsonMode {
		return json.NewEncoder(out).Encode(catalog)
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "Dashboard starters v%d · Dashboard schema %d\n", catalog.Version, catalog.DashboardSchema)
	for _, starter := range catalog.Starters {
		detail := ""
		if starter.SuppliesMetrics {
			detail = " · Supplies metrics"
		}
		fmt.Fprintf(&summary, "\n%s (%s)%s\n  %s\n", starter.Title, starter.ID, detail, starter.Prompt)
	}
	_, err = io.WriteString(out, summary.String())
	return err
}

func writeStarterGuide(out io.Writer, jsonMode bool) error {
	guide, err := mod.StarterGuide()
	if err != nil {
		return err
	}
	if jsonMode {
		return json.NewEncoder(out).Encode(guide)
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "Starter templates v%d\n", guide.Version)
	for _, s := range guide.Starters {
		fmt.Fprintf(&summary, "\n%s · %s (%s) · Schema %d\n  %s\n", s.Kind, s.Title, s.ID, s.SchemaVersion, s.Prompt)
	}
	_, err = io.WriteString(out, summary.String())
	return err
}

func writeStarterPreview(out io.Writer, id string, jsonMode bool) error {
	m, err := mod.InspectStarter(id)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	if !jsonMode {
		encoder.SetIndent("", "  ")
	}
	return encoder.Encode(m)
}
