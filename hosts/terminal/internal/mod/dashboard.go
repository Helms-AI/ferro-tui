package mod

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Component is a declarative, non-executable node in a version 2 dashboard.
type Component struct {
	Kind     string      `json:"kind"`
	Label    string      `json:"label,omitempty"`
	Value    string      `json:"value,omitempty"`
	Tone     string      `json:"tone,omitempty"`
	Shortcut string      `json:"shortcut,omitempty"`
	Binding  string      `json:"binding,omitempty"`
	Action   string      `json:"action,omitempty"`
	Columns  []string    `json:"columns,omitempty"`
	Rows     [][]string  `json:"rows,omitempty"`
	Children []Component `json:"children,omitempty"`
}

// Dashboard builds a preview without registering it or executing any action.
func Dashboard(title string, view []Component) (Manifest, error) {
	m := Manifest{SchemaVersion: dashboardVersion, ID: "preview", Name: "Preview", Menu: "Mods", Title: title, View: view}
	commands, template, err := dashboardActions(view)
	if err != nil {
		return Manifest{}, err
	}
	m.Commands, m.Template = commands, template
	if err := Validate(m); err != nil {
		return Manifest{}, err
	}
	m.View = cloneComponents(view)
	return m, nil
}

func cloneComponents(view []Component) []Component {
	out := slices.Clone(view)
	for i := range out {
		n := &out[i]
		n.Children = cloneComponents(n.Children)
		n.Columns = slices.Clone(n.Columns)
		n.Rows = slices.Clone(n.Rows)
		for j := range n.Rows {
			n.Rows[j] = slices.Clone(n.Rows[j])
		}
	}
	return out
}

func validateDashboard(m Manifest) error {
	if !label(m.Title) || m.Fields != nil || m.Submit != "" {
		return errors.New("dashboard requires a title and no form fields or submit label")
	}
	commands, template, err := dashboardActions(m.View)
	if err != nil {
		return err
	}
	if m.Template != template || !slices.EqualFunc(m.Commands, commands, func(a, b Command) bool {
		return a.ID == b.ID && a.Action == b.Action && a.Label == b.Label && a.Program == "" && a.Args == nil && a.SHA256 == ""
	}) {
		return errors.New("dashboard commands must match its buttons")
	}
	source, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if len(source)+1 > sourceLimit {
		return errors.New("dashboard exceeds 16 KiB")
	}
	return nil
}

type dashboardSpec struct {
	indices    [dashboardDepth]int
	count      int
	references int
	shortcuts  [26]bool
	commands   []Command
}

func dashboardActions(view []Component) ([]Command, string, error) {
	var spec dashboardSpec
	if err := spec.walk(view, 1, false); err != nil {
		return nil, "", err
	}
	if len(spec.commands) == 0 {
		return []Command{{ID: "show", Label: "Show", Action: "render"}}, "Dashboard", nil
	}
	return spec.commands, "", nil
}

// Check depth and total nodes before copying or serializing, including for
// cyclic Go values that could never have come from a JSON manifest.
func (d *dashboardSpec) walk(nodes []Component, depth int, tabGroups bool) error {
	if depth > dashboardDepth || len(nodes) == 0 || len(nodes) > dashboardSize-d.count {
		return fmt.Errorf("dashboard needs nonempty groups, at most %d levels and %d components", dashboardDepth, dashboardSize)
	}
	d.count += len(nodes)
	for i, n := range nodes {
		d.indices[depth-1] = i
		if tabGroups {
			if n.Kind != dashboardGroup {
				return d.compatibility(depth, "kind", "each tab must be a named group", nil)
			}
			if !label(n.Label) {
				return errors.New("each tab must be a named group")
			}
		}
		if !slices.Contains(dashboardKinds, n.Kind) {
			return d.compatibility(depth, "kind", "unknown dashboard component", DashboardCapabilities().Components)
		}
		if !safe(n.Label, 80) || n.Label != "" && !label(n.Label) ||
			n.Binding != "" && n.Kind != dashboardMetric ||
			n.Action != "" && n.Kind != dashboardButton ||
			n.Value != "" && n.Kind != dashboardGroup && n.Kind != dashboardText && n.Kind != dashboardNavigate && n.Kind != dashboardMetricsRef ||
			n.Label != "" && (n.Kind == dashboardNavigate || n.Kind == dashboardMetricsRef) ||
			n.Columns != nil && n.Kind != dashboardTable ||
			n.Rows != nil && n.Kind != dashboardTable && n.Kind != dashboardList ||
			n.Children != nil && n.Kind != dashboardTabs && n.Kind != dashboardGroup {
			return errors.New("invalid label or unrelated component property")
		}
		if n.Tone != "" {
			if n.Kind != dashboardText && (n.Kind != dashboardGroup || n.Label == "") {
				return errors.New("tone applies only to text and group headings")
			}
			switch n.Tone {
			case "default", "accent", "muted":
			default:
				return errors.New("choose default, accent or muted for tone")
			}
		}
		if key := n.Shortcut; key != "" {
			if !tabGroups || len(key) != 1 || key[0] < 'a' || key[0] > 'z' {
				return errors.New("only tabs accept a single lowercase shortcut from a to z")
			}
			index := key[0] - 'a'
			if d.shortcuts[index] {
				return errors.New("tab shortcuts must be unique across the dashboard")
			}
			d.shortcuts[index] = true
		}
		switch n.Kind {
		case dashboardGroup, dashboardTabs:
			if n.Kind == dashboardTabs {
				if len(n.Children) > 8 {
					return errors.New("use at most 8 tabs")
				}
			} else if n.Value != "" && n.Value != "vertical" && n.Value != "horizontal" {
				return errors.New("choose horizontal or vertical for a group")
			}
			if err := d.walk(n.Children, depth+1, n.Kind == dashboardTabs); err != nil {
				return err
			}
		case dashboardText:
			if !safe(n.Value, 512) || strings.TrimSpace(n.Value) == "" {
				return errors.New("use single-line text up to 512 bytes")
			}
		case dashboardMetric:
			if _, ok := LookupMetric(MetricID(n.Binding)); !ok {
				return d.compatibility(depth, "binding", "unknown dashboard metric", DashboardCapabilities().Bindings)
			}
		case dashboardMetricsRef:
			if _, ok := DashboardTarget(DestinationID(n.Value)); !ok {
				return d.compatibility(depth, "value", "use dashboard:<id> for shared metrics", nil)
			}
			d.references++
			if d.references > dashboardReferenceLimit {
				return fmt.Errorf("use at most %d shared metric references per dashboard", dashboardReferenceLimit)
			}
		case dashboardNavigate:
			if _, ok := DestinationLabel(DestinationID(n.Value)); !ok {
				return d.compatibility(depth, "value", "unknown dashboard destination", destinationHints())
			}
		case dashboardList, dashboardTable:
			if err := n.validateRows(); err != nil {
				return err
			}
		case dashboardButton:
			if err := d.button(n.Action, depth); err != nil {
				return err
			}
		default:
			return errors.New("unknown dashboard component")
		}
	}
	return nil
}

func (n Component) validateRows() error {
	width := 1
	if n.Kind == dashboardTable {
		width = len(n.Columns)
		if width < 1 || width > 8 {
			return errors.New("use 1–8 table columns")
		}
		for _, col := range n.Columns {
			if !label(col) {
				return errors.New("invalid column label")
			}
		}
	}
	if len(n.Rows) < 1 || len(n.Rows) > dashboardMaxRows {
		return fmt.Errorf("use 1–%d rows", dashboardMaxRows)
	}
	for _, row := range n.Rows {
		if len(row) != width {
			return errors.New("row width does not match the columns")
		}
		for _, cell := range row {
			if !safe(cell, 160) {
				return errors.New("invalid cell or over 160 bytes")
			}
		}
	}
	return nil
}

// DashboardActionID identifies a built-in action supported by a dashboard button.
type DashboardActionID string

func DashboardActionLabel(id DashboardActionID) (string, bool) {
	switch id {
	case dashboardCheck:
		return "Check project", true
	case dashboardTest:
		return "Run tests", true
	case dashboardBuild:
		return "Build project", true
	default:
		return "", false
	}
}

func (d *dashboardSpec) button(action string, depth int) error {
	name, ok := DashboardActionLabel(DashboardActionID(action))
	if !ok {
		return d.compatibility(depth, "action", "unknown dashboard action", DashboardCapabilities().Actions)
	}
	if !slices.ContainsFunc(d.commands, func(c Command) bool { return c.ID == action }) {
		d.commands = append(d.commands, Command{ID: action, Label: name, Action: action})
	}
	return nil
}
