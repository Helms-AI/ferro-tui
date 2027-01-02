// Command ferro-tui launches a workspace or manages its local tools.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"unicode"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/addon"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/bundle"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/identity"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/studio"
)

const help = `Ferro TUI

  ferro-tui [directory]       Open a project in the terminal
  ferro-tui setup             Install or verify public tools
  ferro-tui doctor [--json]   Locate tools, providers and prerequisites
  ferro-tui actions [--json]  List built-in actions
  ferro-tui mod contracts [--json]
                              Inspect declarative Mod contracts offline
  ferro-tui mod starters [--json]
  ferro-tui mod dashboard-starters [--json]
  ferro-tui mod starter-guide [ID] [--json]
                              List workflow starters and their Chat prompts
  ferro-tui mod contributions [--json]
                              List menu placement and shortcut options
  ferro-tui mod capabilities [--json]
                              List dashboard components, metrics and actions
  ferro-tui mod task-capabilities [--json]
                              List task table limits, views and statuses
  ferro-tui mod theme-capabilities [--json]
                              List built-in theme names and IDs
  ferro-tui mod form-capabilities [--json]
                              List render-only form fields and limits
  ferro-tui mod pane-capabilities [--json]
                              List panes and supported Mod schemas
  ferro-tui mod pack-capabilities [--json]
                              List dashboard pack formats and limits
  ferro-tui mod workflow-capabilities [--json]
                              List workflow template format and limits
  ferro-tui mod check-workflow FILE [--json]
                              Check a workflow template without importing it
  ferro-tui mod check-pack FILE [--json]
                              Validate a local template pack without importing it
  ferro-tui mod check FILE [--json]
                              Validate a local manifest without installing it
  ferro-tui addon list        List private tools
  ferro-tui addon install OWNER/REPO@COMMIT ID
                              Install a reviewed tool at a full Git commit
  ferro-tui --version         Print the version
  ferro-tui --help            Show this help (-h)

Use F1 for shortcuts inside the workspace.
`

type cli struct {
	out     io.Writer
	open    func(dir, config, bin string, extra []runner.Command) error
	install func(context.Context, string, func(string)) (bundle.Report, error)
}

func main() {
	app := cli{out: os.Stdout, open: studio.Run, install: bundle.Install}
	if err := app.run(os.Args[1:]); err != nil {
		if !errors.Is(err, errInvalidManifest) && !errors.Is(err, errInvalidPack) && !errors.Is(err, errInvalidWorkflow) {
			fmt.Fprintln(os.Stderr, "ferro-tui:", display(err.Error()))
		}
		os.Exit(1)
	}
}

func display(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return '�'
		}
		return r
	}, text)
}

func (app cli) run(args []string) error {
	if len(args) == 0 {
		return app.launch(".")
	}
	if len(args) > 1 && args[0] == "mod" {
		return app.modCommand(args[1:])
	}
	if args[0] == "addon" {
		return app.addons(args[1:])
	}
	jsonMode := len(args) == 2 && args[1] == "--json" && (args[0] == "actions" || args[0] == "doctor")
	if len(args) != 1 && !jsonMode {
		return errors.New("unexpected arguments, see ferro-tui --help")
	}
	switch args[0] {
	case "-h", "--help":
		_, err := io.WriteString(app.out, help)
		return err
	case "--version":
		_, err := fmt.Fprintln(app.out, "ferro-tui", studio.Version())
		return err
	case "actions":
		return app.actions(jsonMode)
	case "doctor":
		return app.doctor(jsonMode)
	case "setup":
		return app.setup()
	default:
		if args[0] == "" || strings.HasPrefix(args[0], "-") {
			return errors.New("unknown option, see ferro-tui --help")
		}
		return app.launch(args[0])
	}
}

func configDir() (string, error) {
	base := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		home, err := os.UserHomeDir()
		if err != nil || !filepath.IsAbs(home) {
			return "", errors.New("set HOME or XDG_CONFIG_HOME to an absolute path")
		}
		base = filepath.Join(home, ".config")
	}
	// A preview has its own folder, so it never changes the normal settings.
	return filepath.Join(base, identity.DataFolder), nil
}

func (app cli) launch(path string) error {
	dir, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	// WalkDir only follows the workspace root when passed its canonical path.
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		return fmt.Errorf("open workspace: %w", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("use a directory as the workspace")
	}
	config, err := configDir()
	if err != nil {
		return err
	}
	extra, err := addon.Load(config)
	if err != nil {
		fmt.Fprintln(app.out, "Skipped private tools ·", display(err.Error()), "· ferro-tui addon list for details")
	}
	bin, _ := bundle.DefaultDir() // PATH-only mode on hosts without a bundle.
	return app.open(dir, config, bin, extra)
}

func (app cli) setup() error {
	dir, err := bundle.DefaultDir()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	report, err := app.install(ctx, dir, func(line string) { fmt.Fprintln(app.out, line) })
	if err != nil {
		return err
	}
	fmt.Fprintf(app.out, "Verified %d tools in %s\n", len(report.Installed), display(dir))
	if len(report.Unsupported) > 0 {
		fmt.Fprintln(app.out, "Unavailable on this platform ·", strings.Join(report.Unsupported, ", "))
	}
	return nil
}

func (app cli) addons(args []string) error {
	dir, err := configDir()
	if err != nil {
		return err
	}
	switch {
	case len(args) == 1 && args[0] == "list":
		extra, err := addon.Load(dir)
		if err != nil {
			return err
		}
		if len(extra) == 0 {
			fmt.Fprintln(app.out, "No private tools installed.")
		}
		for _, item := range extra {
			fmt.Fprintf(app.out, "%s  %s\n", item.ID, item.Label)
		}
	case len(args) == 3 && args[0] == "install":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if err := addon.Install(ctx, dir, args[1], args[2]); err != nil {
			return err
		}
		fmt.Fprintf(app.out, "Installed private.%s\n", args[2])
	default:
		return errors.New("use ferro-tui addon list or ferro-tui addon install OWNER/REPO@COMMIT ID")
	}
	return nil
}

type action struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Program string   `json:"program"`
	Detail  string   `json:"detail"`
	Risk    string   `json:"risk"`
	Args    []string `json:"args"`
}

type actionList struct {
	Schema  int      `json:"schema_version"`
	Version string   `json:"version"`
	Actions []action `json:"actions"`
}

func (app cli) actions(jsonMode bool) error {
	result := actionList{Schema: 1, Version: studio.Version()}
	for _, cmd := range studio.Catalog() {
		if !jsonMode {
			fmt.Fprintf(app.out, "%-12s  %-23s  %s\n", cmd.ID, cmd.Label, cmd.Program)
			continue
		}
		result.Actions = append(result.Actions, action{cmd.ID, cmd.Label, cmd.Program, cmd.Detail, cmd.Risk, cmd.Args})
	}
	if jsonMode {
		return json.NewEncoder(app.out).Encode(result)
	}
	return nil
}

type check struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name"`
	Path      string `json:"path,omitempty"`
	Available bool   `json:"available"`
	Purpose   string `json:"purpose,omitempty"`
}
type diagnostics struct {
	Schema        int     `json:"schema_version"`
	Version       string  `json:"version"`
	Platform      string  `json:"platform"`
	BundleError   string  `json:"bundle_error,omitempty"`
	Tools         []check `json:"tools"`
	Providers     []check `json:"providers"`
	Prerequisites []check `json:"prerequisites"`
}

func locate(bin, program, purpose string) check {
	path := runner.Resolve(bin, program)
	return check{Name: program, Available: path != "", Path: path, Purpose: purpose}
}

func inspect() diagnostics {
	d := diagnostics{Schema: 1, Version: studio.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH, Providers: []check{}}
	bin, err := bundle.DefaultDir()
	if err != nil {
		d.BundleError = err.Error()
	}
	var names []string
	for _, cmd := range studio.Catalog() {
		names = append(names, cmd.Program)
	}
	slices.Sort(names)
	for _, name := range slices.Compact(names) {
		d.Tools = append(d.Tools, locate(bin, name, ""))
	}
	for _, p := range agent.Discover() {
		d.Providers = append(d.Providers, check{ID: p.ID, Name: p.Name, Available: true, Path: p.Path})
	}
	d.Prerequisites = []check{locate("", "clang", "Build and test"), locate("", "gh", "Private tool installation")}
	if runtime.GOOS == "linux" {
		d.Prerequisites = append(d.Prerequisites, locate("", "python3", "Capture and Memories require Python 3.11+"))
	}
	return d
}

func (app cli) doctor(jsonMode bool) error {
	d := inspect()
	if jsonMode {
		return json.NewEncoder(app.out).Encode(d)
	}
	fmt.Fprintf(app.out, "Ferro TUI %s · %s\n", d.Version, d.Platform)
	if d.BundleError != "" {
		fmt.Fprintln(app.out, display(d.BundleError))
	}
	printGroup := func(title string, items []check) {
		fmt.Fprintln(app.out, "\n"+title)
		for _, item := range items {
			path := display(item.Path)
			if !item.Available {
				path = "Missing"
			}
			if item.Purpose != "" {
				path += " · " + item.Purpose
			}
			fmt.Fprintf(app.out, "  %-21s %s\n", item.Name, path)
		}
	}
	title := "Tools"
	if bin, err := bundle.DefaultDir(); err == nil {
		home, _ := os.UserHomeDir()
		label := "~/" + strings.TrimPrefix(bin, home+"/")
		for i, item := range d.Tools {
			if item.Available && filepath.Dir(item.Path) == bin {
				d.Tools[i].Path = "Bundled"
				title = "Tools · " + display(label)
			}
		}
	}
	printGroup(title, d.Tools)
	if d.BundleError == "" && slices.ContainsFunc(d.Tools, func(c check) bool { return !c.Available }) {
		fmt.Fprintln(app.out, "Run ferro-tui setup to install available tools.")
	}
	printGroup("AI providers", d.Providers)
	if len(d.Providers) == 0 {
		fmt.Fprintln(app.out, "  Offline · Install Codex or Claude Code, or set FERRO_TUI_OLLAMA_MODEL for Ollama.")
	}
	printGroup("Prerequisites", d.Prerequisites)
	fmt.Fprintln(app.out, "\nPaths only. Versions and sign-in status are unchecked.")
	return nil
}
