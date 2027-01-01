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
	var refs strings.Builder
	for _, ref := range c.References {
		fmt.Fprintf(&refs, "\n  %s · %s<id> · schema %d", ref.Component, ref.Prefix, ref.TargetSchema)
		if ref.RenderOnly {
			refs.WriteString(" · render only")
		}
		if ref.MaxHops > 0 {
			fmt.Fprintf(&refs, " · %d hop", ref.MaxHops)
			if ref.MaxHops != 1 {
				refs.WriteString("s")
			}
		}
	}
	_, err := fmt.Fprintf(out, `Dashboard schema %d
Components    %s
Bindings      %s
Actions       %s
Destinations  %s
References%s
Limits        Up to %d components · maximum depth %d
              %d metric references · %d metrics per reference
`, c.SchemaVersion, strings.Join(c.Components, ", "), strings.Join(c.Bindings, ", "), strings.Join(c.Actions, ", "), strings.Join(c.Destinations, ", "), refs.String(), c.MaxComponents, c.MaxDepth, c.MaxMetricReferences, c.MaxProjectedMetrics)
	return err
}

func writeTaskCapabilities(out io.Writer, jsonMode bool) error {
	c := mod.TaskCapabilities()
	if jsonMode {
		return json.NewEncoder(out).Encode(c)
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "Task contract v%d · Dashboard schema %d\nTable  %s · Up to %d rows\nColumns  %s\n", c.Version, c.DashboardSchema, c.Table, c.MaxRows, strings.Join(c.Columns, ", "))
	for _, view := range c.Views {
		fmt.Fprintf(&summary, "%s (%s) · %s\n", view.Label, view.Destination, strings.Join(view.Statuses, ", "))
	}
	_, err := io.WriteString(out, summary.String())
	return err
}

func writeFormCapabilities(out io.Writer, jsonMode bool) error {
	c := mod.FormCapabilities()
	if jsonMode {
		return json.NewEncoder(out).Encode(c)
	}
	_, err := fmt.Fprintf(out, `Form schema %d
Field kinds  %s
Action       %s only
Limits       Up to %d fields · %d options per select · %d bytes per template
Review       %d bytes per review question · approval required
`, c.SchemaVersion, strings.Join(c.FieldKinds, ", "), c.RenderAction, c.MaxFields, c.MaxOptions, c.MaxTemplateBytes, c.MaxReviewQuestionBytes)
	return err
}

func writePaneCapabilities(out io.Writer, jsonMode bool) error {
	c := mod.PaneCapabilities()
	if jsonMode {
		return json.NewEncoder(out).Encode(c)
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "Pane contract v%d\n", c.Version)
	for _, slot := range c.Slots {
		fmt.Fprintf(&summary, "%-20s  Dashboard schema %d", slot.Label+" ("+slot.ID+")", slot.DashboardSchema)
		if slot.FormSchema != 0 {
			fmt.Fprintf(&summary, " · Form schema %d", slot.FormSchema)
		}
		summary.WriteByte('\n')
	}
	_, err := io.WriteString(out, summary.String())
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

func writePackCapabilities(out io.Writer, jsonMode bool) error {
	c := mod.DashboardPackCapabilities()
	if jsonMode {
		return json.NewEncoder(out).Encode(c)
	}
	legacy := "No"
	if c.LegacyArrayImport {
		legacy = "Yes"
	}
	_, err := fmt.Fprintf(out, "Template pack v%d\nDashboard schema %d\nMaximum size  %d bytes\nAccept arrays  %s\nDefault export  %s\n", c.PackVersion, c.DashboardSchema, c.MaxBytes, legacy, c.DefaultExport)
	return err
}

func writePackCheck(out io.Writer, check mod.DashboardPackCheck, jsonMode bool) error {
	if jsonMode {
		return json.NewEncoder(out).Encode(check)
	}
	if !check.Valid {
		_, err := fmt.Fprintf(out, "Invalid dashboard pack\n%s\n", check.Issue)
		return err
	}
	noun := "templates"
	if check.Templates == 1 {
		noun = "template"
	}
	_, err := fmt.Fprintf(out, "Valid dashboard pack · %d %s\n", check.Templates, noun)
	if err == nil && check.LocalReferences > 0 {
		_, err = fmt.Fprintf(out, "Local references · %d\nTarget registrations are not bundled.\n", check.LocalReferences)
	}
	return err
}

func writeWorkflowCapabilities(out io.Writer, jsonMode bool) error {
	c := mod.WorkflowTemplateCapabilities()
	if jsonMode {
		return json.NewEncoder(out).Encode(c)
	}
	_, err := fmt.Fprintf(out, "Workflow template v%d\nForm schema   %d\nMaximum size  %d bytes\nAction        %s\n", c.PackVersion, c.FormSchema, c.MaxBytes, c.RenderAction)
	return err
}

func writeWorkflowCheck(out io.Writer, check mod.WorkflowTemplateCheck, jsonMode bool) error {
	if jsonMode {
		return json.NewEncoder(out).Encode(check)
	}
	if !check.Valid {
		_, err := fmt.Fprintf(out, "Invalid workflow template\n%s\n", check.Issue)
		return err
	}
	_, err := fmt.Fprintf(out, "Valid workflow template\nFields  %d\n", check.Fields)
	return err
}

func writeThemeCapabilities(out io.Writer, jsonMode bool) error {
	catalog := mod.ThemeCapabilities()
	if jsonMode {
		return json.NewEncoder(out).Encode(catalog)
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "Theme contract v%d\n", catalog.Version)
	for _, theme := range catalog.Themes {
		fmt.Fprintf(&summary, "%s (%s)\n", theme.Name, theme.ID)
	}
	_, err := io.WriteString(out, summary.String())
	return err
}

func writeModContracts(out io.Writer, jsonMode bool) error {
	c := mod.HostContracts()
	if jsonMode {
		return json.NewEncoder(out).Encode(c)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Mod contracts v%d\n", c.Version)
	row := func(label, command string) { fmt.Fprintf(&b, "%-34s mod %s\n", label, command) }
	row(fmt.Sprintf("Dashboard schema %d · %d metrics", c.Dashboard.SchemaVersion, len(c.Metrics)), "capabilities")
	row(fmt.Sprintf("Form schema %d", c.Form.SchemaVersion), "form-capabilities")
	row(fmt.Sprintf("Tasks v%d · %d views", c.Tasks.Version, len(c.Tasks.Views)), "task-capabilities")
	row(fmt.Sprintf("Themes v%d · %d palettes", c.Themes.Version, len(c.Themes.Themes)), "theme-capabilities")
	row(fmt.Sprintf("Panes v%d · %d slots", c.Panes.Version, len(c.Panes.Slots)), "pane-capabilities")
	row(fmt.Sprintf("Dashboard pack v%d", c.DashboardPack.PackVersion), "pack-capabilities")
	row(fmt.Sprintf("Workflow template v%d", c.WorkflowTemplate.PackVersion), "workflow-capabilities")
	_, err := io.WriteString(out, b.String())
	return err
}

func writeContributions(out io.Writer, jsonMode bool) error {
	c := mod.Contributions()
	if jsonMode {
		return json.NewEncoder(out).Encode(c)
	}
	k := c.OpenKey
	_, err := fmt.Fprintf(out, "Mod contributions v%d\nMenus · %s or a custom menu\nPosition · %s\nF9 %s · open_key %s+%s through %s+%s\nDashboard schema %d or render-only form schema %d\n", c.Version, strings.Join(c.Menus, ", "), strings.Join(c.Placement, " or "), k.Menu, k.Modifier, k.Digits[0], k.Modifier, k.Digits[len(k.Digits)-1], k.DashboardSchema, k.FormSchema)
	return err
}
