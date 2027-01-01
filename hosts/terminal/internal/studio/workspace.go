package studio

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/runner"
)

type turn struct {
	report     *requestReport
	rendered   *messageRows
	who, body  string
	incomplete bool
	recovery   agent.RecoveryHint
}
type proposal struct{ kind, body string }
type update struct {
	version          *cliVersion
	providerProgress *agentProgress
	progress         string
	command          runner.Command
	at               time.Time
	chunk            string
	result           *runner.Result
	done             bool
	err              error
}
type editor struct {
	literal                 bool
	edits                   draftEdits
	runes                   []rune
	pos                     int
	columns, firstRow, goal int
}

func (e *editor) set(s string) {
	e.edits = draftEdits{}
	e.runes = []rune(s)
	e.pos, e.firstRow, e.goal = len(e.runes), 0, 0
}
func (e *editor) insert(r rune) bool {
	if len(e.runes) >= inputLimit {
		return false
	}
	e.runes = slices.Insert(e.runes, e.pos, r)
	e.pos++
	e.goal = 0
	return true
}
func (e editor) text() string { return string(e.runes) }

type approvalKind uint8

const (
	actionApproval approvalKind = iota
	sendApproval
	policyApproval
	modAccessApproval
)

type workspace struct {
	themeRequest                                           string
	sharedPalette                                          palette
	selection                                              appearance
	themeChoices                                           []themeChoice
	localPalette                                           palette
	themeSources                                           themeSources
	localThemeID                                           string
	layoutMap                                              layoutMapSelection
	previewCounts                                          requestCounts
	branchName, gitOperation                               string
	links                                                  sourceLinks
	pasteTarget                                            *editor
	choiceProvider                                         providerPicker
	clipboard                                              clipWriter
	copyBlocks                                             []replyBlock
	inspector                                              providerView
	completion                                             completionState
	activity                                               agent.Activity
	details                                                agent.Details
	requested                                              requestSettings
	mods                                                   modWorkspace
	approval                                               approvalKind
	scanned                                                time.Time
	layoutEdited                                           bool
	priorLayout                                            *layoutCheckpoint
	lastChatMove                                           *chatMove
	edits                                                  sourceEdits
	parallel                                               agentPanes
	runs                                                   runBook
	diagnostics                                            diagnosticList
	frame                                                  layoutFrame
	pointer                                                pointerState
	dir, config, bin                                       string
	name, menu, notice, question, busy                     string
	output, resultName, source, attachment, attachmentName string
	commands                                               []runner.Command
	files                                                  []string
	file, tool, choice, focus, scroll                      int
	agents                                                 []agent.Provider
	prefs                                                  preferences
	layout                                                 node
	proposal                                               proposal
	chat                                                   chatRecovery
	history                                                []turn
	live                                                   strings.Builder
	draft, query                                           editor
	confirm                                                func()
	approvalScroll                                         int
	input                                                  func(string)
	updates                                                chan update
	cancel                                                 context.CancelFunc
	started                                                time.Time
	zoom, quit, pasting                                    bool
	ready                                                  map[string]bool
}

func newWorkspace(d, c, b string, p preferences, extra []runner.Command) *workspace {
	return newWorkspaceWithThemes(d, c, b, p, extra, nil)
}

func newWorkspaceWithThemes(d, c, b string, p preferences, extra []runner.Command, project themeProjection) *workspace {
	return newWorkspaceWithCatalog(d, c, b, p, extra, themeSources{installed: project})
}

func newWorkspaceWithCatalog(d, c, b string, p preferences, extra []runner.Command, themes themeSources) *workspace {
	w := &workspace{dir: d, config: c, bin: b, prefs: p, agents: agent.Discover(), commands: append(slices.Clone(spec.Actions), extra...), updates: make(chan update, 128), ready: make(map[string]bool)}
	w.themeSources = themes
	w.open(p.Start)
	w.refresh()
	w.restoreEditPolicy()
	if p.Agent == "" || w.provider().ID == "" && p.Agent != "offline" {
		w.menu = "Welcome"
	}
	return w
}
func (w *workspace) provider() agent.Provider {
	for _, a := range w.agents {
		if a.ID == w.prefs.Agent {
			return a
		}
	}
	return agent.Provider{}
}
func (w *workspace) persist() {
	if e := w.prefs.save(w.config); e != nil {
		w.notice = "Cannot save preferences · " + e.Error()
	}
}
func (w *workspace) remember() {
	if w.name == "" {
		w.layoutEdited = true
		w.notice = "Unsaved layout · Ctrl+P to save"
		return
	}
	w.prefs.Layouts[w.name] = w.layout.clone()
	w.persist()
}
func (w *workspace) open(name string) {
	if w.name != "" {
		w.prefs.Layouts[w.name] = w.layout.clone()
	}
	n, ok := w.prefs.Layouts[name]
	if !ok {
		w.notice = "Unknown layout"
		return
	}
	w.layout = n.clone()
	w.reloadPinned()
	w.focus = 0
	w.zoom = false
	w.scroll = 0
	w.name = name
	w.layoutEdited = false
	w.menuAt("")
}
func (w *workspace) active() *node { return w.layout.leaves()[w.focus] }
func (w *workspace) show(pane string) {
	w.menu = ""
	w.scroll = 0
	for i, n := range w.layout.leaves() {
		if n.Pane == pane {
			w.focus = i
			return
		}
	}
	if home := homeView(pane); home != "" {
		w.open(home)
	} else {
		w.layoutEdited = false
		w.layout = node{Pane: pane}
		w.focus = 0
		w.name = ""
		w.zoom = false
		return
	}
	for i, n := range w.layout.leaves() {
		if n.Pane == pane {
			w.focus = i
			return
		}
	}
	w.layoutEdited = false
	w.layout = node{Pane: pane}
	w.focus = 0
	w.name = ""
}
func (w *workspace) refresh() {
	w.refreshAppearance()
	w.refreshSources()
	for _, cmd := range w.commands {
		w.ready[cmd.ID] = cmd.Risk == "mod" || runner.Resolve(w.bin, cmd.Program) != ""
	}
	git := localGitState(w.dir)
	w.branchName, w.gitOperation = git.branch, git.operation
	w.scanned = time.Now()
}
func (w *workspace) reloadPinned() {
	for _, n := range w.layout.leaves() {
		if n.Pane == "source" && n.local().pinned != "" {
			s := n.local()
			text, _ := w.readSource(s.pinned)
			if text != s.text {
				s.text = text
				s.find(s.query)
			}
		}
	}
}
func (w *workspace) preview() {
	w.source = ""
	if len(w.files) == 0 {
		return
	}
	w.source, _ = w.readSource(w.files[w.file])
}
func (w *workspace) readSource(path string) (string, error) {
	if !filepath.IsLocal(path) || !slices.Contains(w.files, path) {
		return "", fmt.Errorf("File is outside the project or missing · %s", path)
	}
	f, e := os.OpenInRoot(w.dir, path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	stat, e := f.Stat()
	if e != nil || !stat.Mode().IsRegular() {
		return "", fmt.Errorf("Cannot open %s", path)
	}
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil {
		return "", e
	}
	if len(b) > 65536 {
		return string(b[:65536]) + "\n… Preview limited to 64 KiB", nil
	}
	return string(b), nil
}
func (w *workspace) lookup(id string) (runner.Command, bool) {
	for _, c := range w.commands {
		if c.ID == id {
			return c, true
		}
	}
	return runner.Command{}, false
}
func (w *workspace) ask(label string, do func()) {
	w.approval = actionApproval
	w.question = label
	w.confirm = do
	w.approvalScroll = 0
}
func (w *workspace) field(label string, do func(string)) {
	w.menu = label
	w.input = do
	w.query.set("")
}
func (w *workspace) request(c runner.Command) { w.requestTool(c, w.startTool) }
func (w *workspace) requestTool(c runner.Command, launch func(runner.Command)) {
	w.prepareTool(c, func(ready runner.Command) { w.authorize(ready, launch) })
}
func (w *workspace) prepareTool(c runner.Command, ready func(runner.Command)) {
	if c.Risk == "mod" {
		w.openMod(strings.TrimPrefix(c.ID, "mod."))
		return
	}
	if w.busy != "" {
		w.notice = "Finish the active task first"
		return
	}
	if runner.Resolve(w.bin, c.Program) == "" {
		w.notice = "Unavailable · " + filepath.Base(c.Program) + " · Run ferro-tui setup"
		return
	}
	if c.Risk != "private" {
		for idx, arg := range c.Args {
			if arg == "@query" || arg == "@image" {
				label := "Search memories"
				if arg == "@image" {
					label = "Project image path"
				}
				w.field(label, func(v string) {
					if v == "" || strings.HasPrefix(v, "-") {
						w.notice = "Enter a value"
						return
					}
					if arg == "@image" {
						if !filepath.IsLocal(v) {
							w.notice = "Choose a project image"
							return
						}
						path, err := filepath.EvalSymlinks(filepath.Join(w.dir, v))
						rel, e := filepath.Rel(w.dir, path)
						if err != nil || e != nil || !filepath.IsLocal(rel) {
							w.notice = "Choose an existing project image"
							return
						}
						v = path
					}
					c.Args = slices.Clone(c.Args)
					c.Args[idx] = v
					ready(c)
				})
				return
			}
		}
	}
	ready(c)
}
func (w *workspace) authorize(c runner.Command, launch func(runner.Command)) {
	switch c.Risk {
	case "inspect":
		launch(c)
	case "execute", "write", "private":
		w.ask(fmt.Sprintf("Run %s %q once?", c.Program, c.Args), func() { launch(c) })
	default:
		w.notice = "Unrecognized action policy"
	}
}
func (w *workspace) begin(label string) context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	w.cancel = cancel
	w.started = time.Now()
	w.busy = label
	w.notice = ""
	w.scroll = 0
	return ctx
}
func (w *workspace) startTool(cmd runner.Command) {
	if w.busy != "" {
		return
	}
	w.refreshSources()
	w.runs.startedAtRevision = w.runs.revision
	ctx := w.begin(cmd.Label)
	w.runs.active = true
	w.showLive()
	dir, bin, updates := w.dir, w.bin, w.updates
	go func() {
		result := runner.Stream(ctx, dir, bin, cmd, func(p runner.Progress) {
			// Each frame replaces the last, so a slow screen can skip frames.
			select {
			case updates <- update{progress: p.Text}:
			default:
			}
		})
		updates <- update{command: cmd, at: time.Now(), result: &result, done: true}
	}()
}
func (w *workspace) receive(u update) {
	if result := u.version; result != nil {
		w.inspector.versions[result.path] = result.version
		return
	}
	if next := u.providerProgress; next != nil {
		if next.details.ProviderID != "" && next.details.ProviderID != w.prefs.Agent {
			return
		}
		if w.chat.ctx != nil && w.chat.ctx.Err() == nil {
			w.details, w.activity = next.details, next.phase
			w.inspector.limits.observe(next.details, time.Now())
		}
		return
	}
	if u.progress != "" {
		w.runs.progress = u.progress
		if !w.runs.browsing {
			w.output = u.progress
			w.scrollOutput(len(w.output))
		}
		return
	}
	// A buffered chunk can reach the UI after Esc but before the final
	// event. Freeze the visible answer while still processing completion.
	if u.chunk != "" && w.chat.ctx != nil && w.chat.ctx.Err() == nil {
		w.live.WriteString(u.chunk)
	}
	if !u.done {
		return
	}
	// Escape may arrive after the CLI has queued a successful final event.
	// Honor that cancellation before the normal end-of-task cleanup.
	if ctx := w.chat.ctx; ctx != nil && ctx.Err() != nil {
		u.err = ctx.Err()
	}
	w.cancel()
	w.cancel = nil
	w.busy = ""
	if u.result != nil {
		browsing := w.runs.browsing
		w.finishTool(u.command, *u.result, u.at)
		w.finishModTool(*u.result, browsing)
		return
	}
	w.finishChat(u.err)
}
