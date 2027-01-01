package studio

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/agent"
	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const builderMenu = "Build Mod"

var compactDashboard = regexp.MustCompile(`(?i)^(?:please )?make this dashboard more compact[.]?$`)
var stackMetrics = regexp.MustCompile(`(?i)^(?:please )?stack (?:the )?metrics(?: vertically)?\.?$`)
var alignMetrics = regexp.MustCompile(`(?i)^(?:please )?(?:put|arrange) (?:the )?metrics side by side\.?$`)

var sectionIntent = regexp.MustCompile(`(?i)^(?:please )?add ([\pL\pN][\pL\pN _-]{0,79}) as a section\.?$`)
var compoundSection = regexp.MustCompile(`(?i)\b(and|then|or|after|before|with|also)\b`)

var namedKeepStart = regexp.MustCompile(`(?i)^(?:please +)?(?:keep|save) +(?:this +)?as\b`)
var namedKeep = regexp.MustCompile(`(?i)^(?:please +)?(?:keep|save) +(?:this +)?as +("[^"]+"|[\pL\pN][\pL\pN _-]*)[.]?$`)

var keepIntent = regexp.MustCompile(`(?i)^(?:save|keep)(?: (?:this|it|this mod))?(?: (?:under|in) (.{1,64}))?$`)

var buildIntent = regexp.MustCompile(`(?i)^(?:/mod build|(?:please )?(?:build|design) (?:me )?(?:a |a new |an |new )?(?:mod|plugin))(?:[ :]|[.] |[.]?$)`)

var dashboardEntryIntent = regexp.MustCompile(`(?i)^(?:please )?(?:build|design|create) (?:me )?(?:a |a new |new )?(?:(?:project )?dashboard|project[ -]+pulse (?:panel|dashboard|beside chat))(?:[ :]|[,.!?] |[.!?]?$)`)
var builderDestination = regexp.MustCompile(`(?i)[.!?] +put it under ([^.,!?\n]{1,64}?)(?:[.!?]|$)$`)

type builderStage uint8

const (
	builderChat builderStage = iota
	builderReview
	builderWaiting
	builderDiscard
)

type designComparison uint8

const (
	noComparison designComparison = iota
	previousDesign
	currentDesign
)

type modBuilder struct {
	results       *draftReviewResults
	missing       *linkRepair
	repairs       *draftRepairView
	reviewPane    string
	comparedLabel string
	comparison    designComparison
	sections      mod.DashboardSections
	fromPack      bool
	packTitle     string
	original      *mod.Entry
	boundOrigin   *paneState
	issue         *mod.DashboardCompatibilityError
	destination   string
	progress      chan mod.Manifest
	partial       *draftPreview
	history       mod.Draft
	undoAnswers   []map[string]redoAnswer
	redoAnswers   []map[string]redoAnswer
	redoTabs      []int
	preview       draftPreview
	stage         builderStage
	instruction   editor
	turns         []designTurn
	tail          builderTail
	focus         bool
	reviewContent string
	reviewRefs    []mod.DestinationID
	request       agent.Request
	cancel        context.CancelFunc
	replies       <-chan designReply
	base          uint64
}

// Revision advances on undo and redo, even when the design looks unchanged.
func (b *modBuilder) originalDesign() bool {
	return b.original != nil && b.history.Revision() == 1 &&
		(b.original.SchemaVersion == dashboardSchema || b.original.SchemaVersion == formSchema)
}

func (b *modBuilder) canCloseOriginal() bool {
	if !b.originalDesign() || len(b.instruction.runes) != 0 || len(b.turns) != 0 || b.issue != nil {
		return false
	}
	if b.original.SchemaVersion == dashboardSchema {
		return true
	}
	// Painting updates the preview's last rendered answers. Compare its
	// editors directly with the saved defaults, independent of live panes.
	f := b.preview.form
	if f == nil || len(f.fields) != len(b.original.Fields) {
		return false
	}
	for _, field := range b.original.Fields {
		input := f.fields[field.ID]
		if input == nil || f.kinds[field.ID] != field.Kind || input.text() != field.Initial() {
			return false
		}
	}
	return true
}

func (b *modBuilder) stop() {
	if b.cancel != nil {
		b.cancel()
	}
	b.progress, b.partial = nil, nil
	b.cancel, b.replies = nil, nil
	b.stage = builderChat
	b.request = agent.Request{}
	b.reviewContent = ""
	b.reviewRefs = nil
}

func (w *workspace) startBuilder(text string) bool {
	prefix := buildIntent.FindString(text)
	if (prefix == "" && !dashboardEntryIntent.MatchString(text)) || (strings.HasPrefix(text, "/mod ") && w.modByName(strings.TrimSpace(text[5:])) != nil) {
		return false
	}
	if w.busy != "" || w.confirm != nil || w.chat.waiting {
		w.notice = "Finish the current request first"
		return true
	}
	if w.provider().ID == "" {
		w.notice = "Choose an agent or use /mod new offline"
		return true
	}
	b := &w.mods.builder
	b.stop()
	*b = modBuilder{}
	w.draft.set("")
	w.menuAt(builderMenu)
	instruction := strings.TrimSpace(text[len(prefix):])
	if instruction != "" {
		b.instruction.set(instruction)
		w.reviewBuilder()
	}
	return true
}

func (w *workspace) reviewBuilder() {
	provider := w.provider()
	if provider.ID == "" {
		w.notice = "Edits need an agent · Ctrl+S to keep"
		return
	}
	b := &w.mods.builder
	instruction := strings.TrimSpace(b.instruction.text())
	if parts := builderDestination.FindStringSubmatch(instruction); parts != nil {
		if b.original != nil {
			w.notice = "Use F9 to move this Mod after saving"
			return
		}
		b.destination = strings.TrimSpace(parts[1])
		instruction = strings.TrimSuffix(instruction, parts[0])
	}
	var current *mod.Manifest
	if m, ok := b.history.Current(); ok {
		current = &m
	}
	prompt, err := draftPrompt(instruction, current)
	if err != nil {
		w.notice = err.Error()
		return
	}
	b.reviewContent = ""
	b.reviewRefs = nil
	if current != nil && current.SchemaVersion == dashboardSchema {
		b.reviewContent = dashboardContentLabel(current.View)
		b.reviewRefs = current.ReferencedMods()
	}
	b.request = agent.Request{Prompt: prompt, Provider: provider, Model: w.prefs.Models[provider.ID], Effort: w.prefs.requestEffort(provider.ID)}
	b.issue = nil
	b.base = b.history.Revision()
	b.stage = builderReview
	w.scroll = 0
}

func (w *workspace) builderCurrent() bool {
	b := &w.mods.builder
	p := w.provider()
	return p.ID != "" && p == b.request.Provider && b.request.Model == w.prefs.Models[p.ID] && b.request.Effort == w.prefs.requestEffort(p.ID) && b.base == b.history.Revision()
}

func (w *workspace) receiveBuilder(reply designReply) {
	b := &w.mods.builder
	if w.menu != builderMenu || b.stage != builderWaiting {
		return
	}
	defer b.stop()
	if !w.builderCurrent() {
		w.notice = "Draft or agent changed · Retry"
		return
	}
	if reply.err != nil {
		// Keep host guidance separate from the conversation and the next prompt.
		if errors.As(reply.err, &b.issue) {
			w.notice = "Revise request · Enter to review"
			return
		}
		w.notice = reply.err.Error()
		return
	}
	if e := b.original; e != nil {
		if !e.Current() {
			w.notice = revisionChanged
			return
		}
		if reply.proposal.SchemaVersion != e.SchemaVersion || mod.Validate(reply.proposal) != nil {
			w.notice = "Keep the existing Mod type"
			return
		}
		if e.SchemaVersion == 1 {
			retainFormSettings(&reply.proposal, e.Manifest)
		}
	}
	// The local review question stays outside the provider design contract.
	if reply.proposal.SchemaVersion == formSchema {
		reply.proposal.ReviewQuestion = b.preview.entry.ReviewQuestion
	}
	if err := b.history.Push(reply.proposal); err != nil {
		w.notice = err.Error()
		return
	}
	b.recordRevision(reply.proposal)
	w.notice = ""
}

func (b *modBuilder) clearRedo() {
	b.redoAnswers = nil
	b.redoTabs = nil
}

// Record only an index for the exact history entry that will be restored.
// Existing tabs already follow their labels across insertions and reorders.
func (b *modBuilder) rememberRedo(previous mod.Manifest) {
	b.redoAnswers = append(b.redoAnswers, b.preview.removedAnswers(previous))
	selected := -1
	if i, ok := b.preview.dashboard.tabs["/0"]; ok && i >= len(rootTabs(previous)) && i < len(rootTabs(b.preview.entry.Manifest)) {
		selected = i
	}
	b.redoTabs = append(b.redoTabs, selected)
}

func (b *modBuilder) recordRevision(next mod.Manifest) {
	b.comparison = noComparison
	b.clearRedo()
	b.rememberUndo(next)
	b.showRevision(b.instruction.text(), next)
	b.instruction.set("")
}

// Keyboard history navigation can happen while the next instruction is being typed.
func (b *modBuilder) showRevision(request string, next mod.Manifest) {
	b.issue = nil
	b.turns = append(b.turns, designTurn{request, designSummary(b.preview.entry.Manifest, next)})
	b.preview.update(next)
	if len(b.turns) > 20 {
		b.turns = b.turns[1:]
	}
}

func (w *workspace) builderKey(k *tcell.EventKey) {
	b := &w.mods.builder
	key := k.Key()
	if b.results != nil {
		if !w.pasting && b.results.key(w, k) {
			b.results = nil
			w.notice = ""
		}
		return
	}
	if !w.pasting && key == tcell.KeyCtrlK && w.reviewableDraft() {
		w.reviewDraft()
		return
	}
	if b.repairs != nil {
		w.draftRepairKey(b.repairs, k)
		return
	}
	dashboard := b.focus && b.preview.entry.SchemaVersion == 2
	if w.pasting {
		if b.stage != builderChat {
			return
		}
		var r rune
		switch key {
		case tcell.KeyRune:
			r = k.Rune()
		case tcell.KeyEnter, tcell.KeyCtrlJ, tcell.KeyTab:
			r = ' '
		default:
			return
		}
		if dashboard {
			b.focus = false
		}
		e := &b.instruction
		if b.focus {
			e = b.preview.textField()
		}
		// A pasted Markdown table needs physical row boundaries. Keep the
		// ordinary single-line handling for other requests and form fields.
		if e == &b.instruction && (key == tcell.KeyEnter || key == tcell.KeyCtrlJ) && tablePasteStart.MatchString(strings.TrimSpace(string(e.runes[:min(128, len(e.runes))]))) {
			r = '\n'
		}
		if e != nil && !e.insert(r) {
			w.notice = pasteTruncated
		}
		return
	}
	// Preserve visible tab shortcuts and resume the existing instruction
	// for all other plain typing.
	if b.stage == builderChat && dashboard && key == tcell.KeyRune && k.Modifiers() & ^tcell.ModShift == 0 && !b.preview.dashboard.hasVisibleShortcut(k) {
		b.focus = false
	}
	w.notice = ""
	if key == tcell.KeyEscape || key == tcell.KeyCtrlC {
		switch {
		case b.stage != builderChat:
			b.stop()
		case b.focus:
			b.focus = false
		case b.canCloseOriginal():
			*b = modBuilder{}
			w.menuAt("")
		case b.history.Revision() > 0:
			b.stage = builderDiscard
		default:
			w.draft.set("/mod build " + b.instruction.text())
			*b = modBuilder{}
			w.menuAt("")
		}
		return
	}
	switch b.stage {
	case builderDiscard:
		if key == tcell.KeyRune && k.Rune() == 'y' {
			*b = modBuilder{}
			w.menuAt("")
		}
		return
	case builderWaiting:
		return
	case builderReview:
		switch key {
		case tcell.KeyPgUp, tcell.KeyPgDn:
			w.pageDesign(key)
		case tcell.KeyUp:
			w.scroll = max(0, w.scroll-1)
		case tcell.KeyDown:
			w.scroll++
		case tcell.KeyEnter:
			if b.original != nil && !b.original.Current() {
				b.stop()
				w.notice = revisionChanged
				return
			}
			if !w.builderCurrent() {
				b.stop()
				w.notice = "Agent changed · Review again"
				return
			}
			ctx, cancel := context.WithCancel(context.Background())
			b.cancel = cancel
			b.stage = builderWaiting
			b.progress = make(chan mod.Manifest, 4)
			b.replies = requestDraft(ctx, b.request, w.parallel.stream, b.progress)
		}
		return
	}
	switch key {
	case tcell.KeyTab, tcell.KeyBacktab:
		if b.history.Revision() > 0 {
			b.focus = !b.focus
		}
	case tcell.KeyCtrlZ, tcell.KeyCtrlY:
		if key == tcell.KeyCtrlZ && !b.history.Undo() || key == tcell.KeyCtrlY && !b.history.Redo() {
			w.notice = "No more revisions"
			return
		}
		if b.comparison != noComparison {
			b.comparison = currentDesign
			if key == tcell.KeyCtrlY {
				b.comparison = previousDesign
			}
		}
		action := "Undo"
		if key == tcell.KeyCtrlY {
			action = "Redo"
		}
		m, _ := b.history.Current()
		if key == tcell.KeyCtrlZ {
			b.rememberRedo(m)
		}
		if key == tcell.KeyCtrlY {
			b.rememberUndo(m)
		}
		tab := b.preview.movedHistoryTab(m)
		if tab < 0 {
			tab = b.preview.renamedHistoryTab(m)
		}
		b.showRevision(action, m)
		if tab >= 0 && b.preview.dashboard.selected == "" {
			b.preview.selectRootTab(tab)
		}
		stack := &b.undoAnswers
		if key == tcell.KeyCtrlY {
			stack = &b.redoAnswers
			if last := len(b.redoTabs) - 1; last >= 0 {
				index := b.redoTabs[last]
				b.redoTabs = b.redoTabs[:last]
				if index >= 0 && index < len(rootTabs(m)) {
					b.preview.selectRootTab(index)
				}
			}
		}
		if last := len(*stack) - 1; last >= 0 {
			b.preview.restoreAnswers((*stack)[last])
			(*stack)[last] = nil
			*stack = (*stack)[:last]
		}
	case tcell.KeyCtrlS:
		w.keepBuilder("")
	default:
		if b.focus {
			b.preview.key(k)
			return
		}
		if key == tcell.KeyEnter {
			if !w.localBuilderAction() {
				w.reviewBuilder()
			}
			return
		}
		b.instruction.edit(k)
	}
}

var savedSectionStart = regexp.MustCompile(`(?i)^(?:please )?add saved dashboard\b`)
var savedSectionIntent = regexp.MustCompile(`(?i)^(?:please )?add saved dashboard ([\pL\pN][\pL\pN _-]{0,79}) as a section\.?$`)

func (w *workspace) localDraftEdit(text string) (bool, error) {
	b := &w.mods.builder
	if name, matched, err := requestedDraftName(text); matched {
		if err != nil {
			return true, err
		}
		// A new title also supplies the initial catalog name for new Mods.
		// Existing registrations keep their name and ID on save.
		if b.original == nil && !w.availableModName(name) {
			return true, errors.New(w.notice)
		}
		return true, b.history.Rename(name)
	}
	if matched, err := editWorkflowReview(&b.history, text); matched {
		return true, err
	}
	if matched, err := w.addWorkflowStep(text); matched {
		return true, err
	}
	if matched, err := w.addWorkflowFields(text); matched {
		return true, err
	}
	if b.preview.entry.SchemaVersion != 1 {
		return w.localDashboardEdit(text)
	}
	if matched, err := b.editFormField(text); matched {
		return true, err
	}
	if literal, label, matched, err := requestedWorkflowField(text); matched {
		if err != nil {
			return true, err
		}
		return true, b.history.Parameterize(literal, label)
	}
	if label, matched, err := requestedToggleField(text); matched {
		if err != nil {
			return true, err
		}
		return true, b.history.AddToggleField(label)
	}
	if label, options, matched, err := requestedChoiceField(text); matched {
		if err != nil {
			return true, err
		}
		return true, b.history.AddChoiceField(label, options)
	}
	label, matched, err := requestedTextField(text)
	if matched && err != nil {
		if b.preview.fieldExample == "" {
			return true, errors.New("Choose a distinct text field name")
		}
		return true, errors.New(b.preview.fieldExample)
	}
	if !matched || err != nil {
		return matched, err
	}
	return true, b.history.AddTextField(label)
}

func (w *workspace) localDashboardEdit(text string) (bool, error) {
	b := &w.mods.builder
	if b.preview.entry.SchemaVersion != mod.DashboardCapabilities().SchemaVersion {
		return false, nil
	}
	text = strings.TrimSpace(text)
	if taskRepairRequest.MatchString(text) {
		return true, b.history.RepairTaskTable()
	}
	if name, remove, matched, err := parseMetricReference(text); matched {
		if err != nil {
			return true, err
		}
		return true, w.editMetricReference(name, remove)
	}
	if title, matched, err := requestedSectionRemoval(text); matched {
		if err != nil {
			return true, err
		}
		return true, b.history.RemoveDashboardSection(title)
	}
	if title, matched, err := requestedPackSection(text); matched {
		if err != nil {
			return true, err
		}
		return true, b.history.AddPackSection(b.sections, title)
	}
	if from, to, matched, err := requestedModRelink(text); matched {
		if err != nil {
			return true, err
		}
		return true, b.history.ReplaceDashboardDestination(from, to)
	}
	if id, remove, matched, err := requestedDestinationEdit(text); matched {
		if err != nil {
			return true, err
		}
		if remove {
			return true, b.history.RemoveDashboardDestination(id)
		}
		return true, b.history.AddDashboardDestination(id)
	}
	if id, matched, err := requestedMetricRemoval(text); matched {
		if err != nil {
			return true, err
		}
		return true, b.history.RemoveDashboardMetric(id)
	}
	if from, to, matched, err := requestedMetricReplacement(text); matched {
		if err != nil {
			return true, err
		}
		return true, b.history.ReplaceDashboardMetric(from, to)
	}
	switch {
	case compactDashboard.MatchString(text):
		return true, b.history.CompactDashboardMetrics()
	case stackMetrics.MatchString(text):
		return true, b.history.ArrangeDashboardMetrics(false)
	case alignMetrics.MatchString(text):
		return true, b.history.ArrangeDashboardMetrics(true)
	}
	if savedSectionStart.MatchString(text) {
		match := savedSectionIntent.FindStringSubmatch(text)
		if match == nil {
			return true, errors.New("Try “Add saved dashboard Pulse as a section”")
		}
		source, err := w.dashboardForComposition(strings.TrimSpace(match[1]))
		if err != nil {
			return true, err
		}
		return true, b.history.AddSavedSection(source)
	}
	if match := sectionIntent.FindStringSubmatch(text); match != nil && !compoundSection.MatchString(match[1]) {
		return true, b.history.AddDashboardSection(match[1])
	}
	if id, remove, matched, err := requestedButtonEdit(text); matched {
		if err != nil {
			return true, err
		}
		if remove {
			return true, b.history.RemoveDashboardButton(id)
		}
		return true, b.history.AddDashboardButton(id)
	}
	if binding, ok := requestedDashboardMetric(text); ok {
		return true, b.history.AddDashboardMetric(binding)
	}
	return false, nil
}

func (w *workspace) applyDraftEdit(instruction string) bool {
	b := &w.mods.builder
	if table, matched, err := parseTablePaste(instruction); matched {
		if err == nil {
			err = b.history.AddSearchableTable(table)
		}
		if err != nil {
			w.notice = err.Error()
			return true
		}
		next, _ := b.history.Current()
		b.recordRevision(next)
		return true
	}
	if b.preview.entry.SchemaVersion == dashboardSchema {
		if w.choosePackInsert(instruction) || w.mapTaskStatus(instruction) || w.addTaskLinks(instruction) {
			return true
		}
		if repairDraftRequest.MatchString(strings.TrimSpace(instruction)) {
			w.reviewDraftLinks()
			return true
		}
		resolved, err := w.resolveLocalLink(instruction)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		instruction = resolved
	}
	if w.applyDashboardTask(instruction) || w.applyTabEdit(instruction) {
		return true
	}
	if matched, err := w.localDraftEdit(instruction); matched {
		if err != nil {
			w.notice = err.Error()
			return true
		}
		next, _ := b.history.Current()
		b.recordRevision(next)
		return true
	}
	return false
}

// Recognize only complete local instructions. These never leave the host.
func (w *workspace) localBuilderAction() bool {
	b := &w.mods.builder
	instruction := b.instruction.text()
	if text := strings.TrimSpace(instruction); namedKeepStart.MatchString(text) {
		if b.original != nil {
			w.notice = "Copy the Mod in Chat to start a separate draft"
			return true
		}
		match := namedKeep.FindStringSubmatch(text)
		if match == nil || (!strings.HasPrefix(match[1], `"`) && compoundSection.MatchString(match[1])) {
			w.notice = "Try “Keep as Release Watch”"
			return true
		}
		name := strings.Trim(match[1], `"`)
		if w.availableModName(name) {
			w.stageNewMod("", name)
		}
		return true
	}
	if b.history.Revision() == 0 {
		return false
	}
	if w.chooseWorkflowStep(instruction) || w.applyDraftEdit(instruction) {
		return true
	}
	text := strings.TrimSuffix(strings.TrimSpace(instruction), ".")
	switch strings.ToLower(text) {
	case "undo", "undo that", "/undo":
		b.instruction.set("")
		w.builderKey(tcell.NewEventKey(tcell.KeyCtrlZ, 0, 0))
	case "redo", "redo that", "/redo":
		b.instruction.set("")
		w.builderKey(tcell.NewEventKey(tcell.KeyCtrlY, 0, 0))
	default:
		matches := keepIntent.FindStringSubmatch(text)
		if matches == nil {
			return false
		}
		menu := strings.TrimSpace(matches[1])

		if len(menu) > 64 || clean(menu) != menu {
			w.notice = "Choose a short menu name"
			return true
		}
		b.instruction.set("")
		w.keepBuilder(menu)
	}
	return true
}

func (w *workspace) keepBuilder(menu string) {
	b := &w.mods.builder
	if b.original != nil {
		if m, ok := b.history.Current(); ok {
			w.reviewRevision(m, menu)
		}
		return
	}
	w.stageNewMod(menu, "")
}

func (w *workspace) stageNewMod(menu, requestedName string) {
	b := &w.mods.builder
	if menu == "" {
		menu = b.destination
	}
	if menu == "" {
		menu = "Mods"
	}
	if len(menu) > 64 || clean(menu) != menu {
		w.notice = "Choose a short menu name"
		return
	}
	m, ok := b.history.Current()
	if !ok {
		w.notice = "Design a form first"
		return
	}
	if r := b.missing; r != nil {
		if requestedName == "" {
			requestedName = r.broken.id
		}
		if !w.checkDependencySave(r, modID(requestedName), m) || !w.availableModName(requestedName) {
			return
		}
	}
	name := m.Title
	if len(name) > 64 || modID(name) == "mod" {
		name = "My Mod"
	}
	named := requestedName != ""
	if named {
		name = requestedName
	} else {
		suggested := suggestedModName(name, w.mods.entries)
		named = suggested != name
		if named {
			var err error
			m, err = m.WithTitle(suggested)
			if err != nil {
				w.notice = err.Error()
				return
			}
		}
		name = suggested
	}
	folder := w.prefs.ModDirectory
	if folder == "" {
		folder = filepath.Join(w.config, "mods")
	}
	w.mods.wizard = modWizard{fromBuilder: true, named: named, name: name, menu: menu, folder: folder, kind: designTemplate, design: modDesign{proposal: m}}
	w.menuAt(wizardMenu)
	w.wizardStep(5)
}

// Keep missing inputs in memory only while the corresponding undo is reachable.
func (b *modBuilder) rememberUndo(next mod.Manifest) {
	depth := b.history.UndoDepth()
	if depth == 0 || b.preview.form == nil {
		return
	}
	b.undoAnswers = append(b.undoAnswers, b.preview.removedAnswers(next))
	for len(b.undoAnswers) > depth {
		b.undoAnswers[0] = nil
		b.undoAnswers = b.undoAnswers[1:]
	}
}
