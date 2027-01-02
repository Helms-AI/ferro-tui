package studio

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Helms-AI/ferro-tui/hosts/terminal/internal/mod"
	"github.com/gdamore/tcell/v2"
)

const wizardMenu = "Create Mod"

var createIntent = regexp.MustCompile(`(?i)^(?:(?:please )?create (?:a |an |new |a new )?mod|/mod new)(?:[ .:]|$)`)
var menuIntent = regexp.MustCompile(`(?i)\bin\s+(?:(?:a\s+)?new\s+|the\s+)?([^.,!?\n]{1,64}?)\s+menu\b`)
var modSlug = regexp.MustCompile(`[^a-z0-9]+`)
var wizardSteps = []string{"Name", "Template", "Folder", "Menu", "Position", "Review"}
var starterNames = []string{"Greeting", "Project checks", "Formatted report"}
var menuNames = mod.Contributions().Menus
var placements = []string{"At end", "Before", "After"}

type modWizard struct {
	saveBlocked                               string
	showJSON                                  bool
	fromBuilder, named                        bool
	design                                    modDesign
	step, kind, placement                     int
	name, folder, menu, neighbor, description string
}

func (w *workspace) modChat(text string) bool {
	if w.createStarterTabs(text) || w.namedTemplate(text) || w.previewBundledDashboard(text) || w.createMissingFromChat(text) || w.browseDependencies(text) || w.browseProjectBoards(text) || w.browseDashboardUsage(text) {
		return true
	}
	if linkHealthRequest(text) {
		w.browseBrokenLinks()
		return true
	}
	if workflowLauncherRequest(text) {
		w.chooseLauncher(launcherMenu)
		return true
	}
	if dashboardLauncherRequest(text) {
		w.chooseLauncher(dashboardLauncherMenu)
		return true
	}
	if w.stageMenuMove(text) || w.stageShortcut(text) || w.stageModConsent(text) || w.diagnoseMod(text) || w.stageModActivation(text) {
		return true
	}
	if name, matched, err := parseWorkflowOpen(text); matched {
		if err != nil {
			w.notice = err.Error()
			return true
		}
		if !w.canPreviewTemplate() {
			return true
		}
		entry, err := w.verifiedWorkflowSource(name)
		if err != nil {
			w.notice = err.Error()
			return true
		}
		if w.openMod(entry.ID) {
			w.draft.set("")
		}
		return true
	}
	if w.recoverManifest(text) {
		return true
	}
	if name, ok := chatFixIntent(text); ok {
		w.fixManifest(name)
		return true
	}
	if w.repairModRequest(text) {
		return true
	}
	if w.editDashboardFromChat(text) || w.editWorkflowFromChat(text) {
		return true
	}
	if w.stageWorkflowExport(text) || w.stageWorkflowImport(text) || w.staleFormExample(text) || w.stageStatusRequest(text) || w.stagePaneRequest(text) || w.stageTemplateRequest(text) {
		return true
	}
	if workflowRequest(text) {
		w.chooseWorkflowSource()
		return true
	}
	if w.chooseStarter(text) || w.startTextWorkflow(text, "") || w.namedStarter(text) {
		return true
	}
	if title, matched := starterFormRequest(text); matched {
		w.previewStarterForm(title)
		return true
	}
	if w.startMetricComposition(text) || w.startMetricRollup(text) || w.startDestinationDashboard(text) {
		return true
	}
	if title := requestedDashboardStarter(text); title != "" {
		w.previewNamedDashboard(title)
		return true
	}
	if pausedModsRequest(text) {
		w.browsePausedMods()
		return true
	}
	if w.workflowLibraryRequest(text) {
		w.browseSavedWorkflows()
		return true
	}
	if w.dashboardLibraryRequest(text) {
		w.browseSavedDashboards()
		return true
	}
	if w.stageDesignHistory(text) || w.stageFormRestore(text) || w.dashboardRestoreIntent(text) || w.dashboardInspectIntent(text) ||
		w.dashboardCopyIntent(text) || w.browseTemplates(text) {
		return true
	}
	if w.openGuide(text) {
		return true
	}
	if (text == "/mod edit" || strings.HasPrefix(text, "/mod edit ")) && w.modByName(strings.TrimSpace(text[5:])) == nil {
		w.reviseNamed(strings.TrimSpace(text[len("/mod edit"):]))
		return true
	}
	if w.savedEdit(text) || w.startBuilder(text) {
		return true
	}
	if hit := createIntent.FindString(text); hit != "" {
		w.draft.set("")
		w.createMod(strings.TrimSpace(text[len(hit):]))
		return true
	}
	if text == "/mods" || text == "/mod" {
		w.draft.set("")
		w.menuAt("Mods")
		return true
	}
	if arg, ok := strings.CutPrefix(text, "/mod "); ok {
		if e := w.modByName(strings.TrimSpace(arg)); e != nil {
			if w.openMod(e.ID) {
				w.draft.set("")
			}
		} else {
			w.notice = "Unknown Mod · F9 to browse"
		}
		return true
	}
	return false
}

func modID(name string) string {
	id := strings.Trim(modSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if id == "" || id[0] < 'a' || id[0] > 'z' {
		id = "mod-" + id
	}
	return strings.TrimRight(id[:min(48, len(id))], "-")
}
func (w *workspace) createMod(intent string) {
	w.mods.wizard.design.stop()
	z := modWizard{menu: "Mods", description: strings.Join(strings.Fields(intent), " ")}
	if match := menuIntent.FindStringSubmatch(intent); match != nil {
		z.menu = strings.Trim(strings.TrimSpace(match[1]), "\"'“”")
	}
	lower := strings.ToLower(intent)
	if strings.Contains(lower, "check") || strings.Contains(lower, "test") {
		z.kind = 1
	} else if strings.Contains(lower, "report") {
		z.kind = 2
	}
	for _, prefix := range []string{"called ", "named "} {
		if strings.HasPrefix(lower, prefix) {
			intent = intent[len(prefix):]
			break
		}
	}
	for _, marker := range []string{" that ", " to ", " in ", " for ", ".", "\n", ","} {
		if ix := strings.Index(strings.ToLower(intent), marker); ix >= 0 && ix <= len(intent) {
			intent = intent[:ix]
		}
	}
	if !strings.HasPrefix(lower, "that ") && !strings.HasPrefix(lower, "to ") && len(intent) <= 48 {
		z.name = strings.Trim(strings.TrimSpace(intent), "\"'“”")
	}
	if z.name == "" && z.kind > 0 {
		z.name = starterNames[z.kind]
	}
	w.mods.wizard = z
	w.menuAt(wizardMenu)
	w.wizardStep(0)
}
func (w *workspace) wizardStep(index int) {
	z := &w.mods.wizard
	z.saveBlocked = ""
	z.step = index
	z.showJSON = false
	w.scroll = 0
	switch index {
	case 0:
		w.query.set(z.name)
	case 1:
		w.query.set("")
	case 2:
		if z.folder == "" {
			z.folder = w.prefs.ModDirectory
			if z.folder == "" {
				z.folder = filepath.Join(w.config, "mods")
			}
		}
		w.query.set(z.folder)
	case 3:
		w.query.set(z.menu)
	case 4:
		w.query.set(z.neighbor)
	case 5:
		w.query.set("")
	}
}
func (w *workspace) modFolder(value string) string {
	if strings.HasPrefix(value, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, value[2:])
		}
	}
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return filepath.Join(w.dir, value)
}
func (z modWizard) manifest() mod.Manifest {
	m := mod.Manifest{SchemaVersion: 1, Name: z.name, ID: modID(z.name), Title: z.name, Menu: z.menu}
	if z.placement == 1 {
		m.Before = z.neighbor
	} else if z.placement == 2 {
		m.After = z.neighbor
	}
	switch z.kind {
	case designTemplate:
		d := z.design.proposal
		m.SchemaVersion, m.View = d.SchemaVersion, d.View
		m.ReviewQuestion = d.ReviewQuestion
		m.Title, m.Template, m.Fields, m.Commands = d.Title, d.Template, d.Fields, d.Commands
		if z.named && d.SchemaVersion == 2 {
			m.Title = z.name
		}
	case 1:
		m.Fields = []mod.Field{{ID: "filter", Kind: "text", Label: "Filter diagnostics"}, {ID: "failures", Label: "Failures only", Kind: "toggle"}}
		m.Commands = []mod.Command{{ID: "check", Label: "Check project", Action: "check"}, {ID: "test", Label: "Run tests", Action: "test"}, {ID: "build", Label: "Build project", Action: "build"}}
	default:
		starter := "Greeting"
		if z.kind == 2 {
			starter = "Status report"
		}
		form, err := mod.StarterDraft(starter, z.name)
		if err != nil {
			return mod.Manifest{}
		}
		m.Template, m.Fields, m.Commands = form.Template, form.Fields, form.Commands
	}
	return m
}
func (w *workspace) wizardKey(k *tcell.EventKey) {
	z := &w.mods.wizard
	if z.design.stage != designIdle {
		w.designKey(k)
		return
	}
	key := k.Key()
	if z.fromBuilder {
		if key == tcell.KeyEscape || key == tcell.KeyBacktab || key == tcell.KeyCtrlC {
			w.mods.wizard = modWizard{}
			w.menuAt(builderMenu)
			return
		}
		if z.step == 5 && key == tcell.KeyCtrlR && z.design.proposal.SchemaVersion == dashboardSchema {
			w.reviewDraftLinks()
			if v := w.mods.builder.repairs; v != nil {
				v.fromReview = true
				v.reviewScroll = w.scroll
				w.menuAt(builderMenu)
			}
			return
		}
		if z.step == 5 && key == tcell.KeyCtrlE {
			w.wizardStep(0)
			return
		}
	}
	if key == tcell.KeyEscape || key == tcell.KeyBacktab {
		if z.step == 0 {
			w.menuAt("")
		} else {
			w.wizardStep(z.step - 1)
		}
		return
	}
	delta := 1
	if key == tcell.KeyUp || key == tcell.KeyLeft {
		delta = -1
	}
	move := key == tcell.KeyTab || key == tcell.KeyUp || key == tcell.KeyDown
	switch {
	case z.step == 1 && (move || key == tcell.KeyLeft || key == tcell.KeyRight):
		count := len(starterNames)
		if w.provider().ID != "" {
			count++
		}
		z.kind = (z.kind + delta + count) % count
		return
	case z.step == 3 && move:
		w.query.set(menuNames[(slices.Index(menuNames, w.query.text())+delta+len(menuNames))%len(menuNames)])
		return
	case z.step == 4 && move:
		z.placement = (z.placement + delta + len(placements)) % len(placements)
		return
	case z.step == 5 && (key == tcell.KeyPgDn || key == tcell.KeyPgUp):
		w.pageDesign(key)
		return
	case z.step == 5 && key == tcell.KeyTab:
		z.showJSON = !z.showJSON
		w.scroll = 0
		return
	case z.step == 5 && move:
		w.scroll = max(0, w.scroll+delta)
		return
	case key != tcell.KeyEnter:
		if w.wizardText() {
			w.query.edit(k)
		}
		return
	}
	v := strings.TrimSpace(w.query.text())
	if clean(v) != v {
		w.notice = "Use one line of text"
		return
	}
	switch z.step {
	case 0:
		if v == "" || len(v) > 64 || modID(v) == "mod" {
			w.notice = "Enter a name with letters or numbers"
			return
		}
		if z.fromBuilder && z.design.proposal.SchemaVersion == 2 && v != z.name {
			if !w.availableModName(v) {
				return
			}
			z.named = true
		}
		z.name = v
	case 1:
		if z.kind == 2 {
			if _, err := mod.StatusReportTemplate(); err != nil {
				w.notice = err.Error()
				return
			}
		}
		if z.kind == designTemplate {
			if w.provider().ID == "" {
				w.notice = "Connect an agent first"
				return
			}
			if z.description == "" {
				z.description = z.name
			}
			z.design.stage = designEditing
			w.query.set(z.description)
			return
		}
	case 2:
		if v == "" {
			w.notice = "Choose a folder"
			return
		}
		z.folder = w.modFolder(v)
	case 3:
		if v == "" || len(v) > 64 {
			w.notice = "Enter a menu name"
			return
		}
		z.menu = v
	case 4:
		if z.placement != 0 && v == "" {
			w.notice = "Enter a menu item to position beside"
			return
		}
		z.neighbor = v
		if err := mod.Validate(z.manifest()); err != nil {
			w.notice = err.Error()
			return
		}
	case 5:
		if warning := w.dependencyWarning(); warning != "" {
			w.notice = "Return to the preview with Esc"
			return
		}
		if z.named && !w.availableModName(z.name) {
			return
		}
		m := z.manifest()
		if z.fromBuilder && !w.checkDependencySave(w.mods.builder.missing, m.ID, m) {
			z.saveBlocked, _, _ = strings.Cut(w.notice, " · ")
			w.notice = "Return to the preview with Esc"
			return
		}
		if err := w.modCatalog().Create(filepath.Join(z.folder, m.ID), m); err != nil {
			w.notice = err.Error()
			return
		}
		reviewPane := ""
		if z.fromBuilder {
			reviewPane = w.mods.builder.reviewPane
			w.mods.builder = modBuilder{}
		}
		w.prefs.ModDirectory = z.folder
		w.persist()
		path, err := filepath.EvalSymlinks(filepath.Join(z.folder, m.ID, "mod.json"))
		if err != nil {
			w.beginModScan("", true)
			w.notice = "Created file moved · check F9"
			return
		}
		source, _ := json.MarshalIndent(m, "", "  ") // Create validated and serialized the same value.
		w.reloadSavedMod(m.ID, path, string(source)+"\n")
		w.mods.reviewPane = reviewPane
		return
	}
	if z.fromBuilder {
		if z.step == 0 {
			w.wizardStep(2)
			return
		}
		if z.step == 3 {
			if err := mod.Validate(z.manifest()); err != nil {
				w.notice = err.Error()
				return
			}
			w.wizardStep(5)
			return
		}
	}
	w.wizardStep(z.step + 1)
}
func (w *workspace) wizardText() bool {
	z := w.mods.wizard
	return z.design.stage == designEditing || z.step == 0 || z.step == 2 || z.step == 3 || z.step == 4 && z.placement > 0
}
func (w *workspace) drawWizard(p painter, r rect) {
	z := w.mods.wizard
	title := fmt.Sprintf("Create Mod    %d / %d", z.step+1, len(wizardSteps))
	if z.fromBuilder {
		title = "Save Mod"
	}
	p.line(r, 0, title, p.Text, p.Canvas, true)
	if warning := w.dependencyWarning(); warning != "" {
		p.line(r, 1, warning, p.Warning, p.Canvas, true)
	}
	if z.design.stage != designIdle {
		w.drawDesign(p, r)
		return
	}
	label := wizardSteps[z.step]
	if z.step == 5 && z.showJSON {
		label = "mod.json"
	}
	if z.step == 2 {
		label = "Mods folder"
	}
	if z.step == 1 || z.step >= 4 {
		p.line(r, 2, label, p.Good, p.Canvas, true)
	}
	switch z.step {
	case 1:
		var rows []option
		for i, name := range starterNames {
			rows = append(rows, option{label: name, detail: []string{"Text input", "Check, test or build", "Form and Markdown"}[i]})
		}
		if w.provider().ID != "" {
			rows = append(rows, option{label: "Design with " + w.agentName(), detail: "Custom form"})
		}
		p.list(rect{r.x, r.y + 4, r.w, min(r.h-4, len(rows))}, rows, z.kind, true)
	case 5:
		m := z.manifest()
		var raw []byte
		// The creation wizard can receive a provider design without a builder
		// preview. Keep its exact manifest in the scrollable approval record.
		if z.showJSON || !z.fromBuilder {
			var err error
			raw, err = json.MarshalIndent(m, "", "  ")
			if err != nil {
				p.line(r, 3, "Cannot display the manifest", p.Warning, p.Canvas, true)
				return
			}
		}
		if z.showJSON {
			w.designLines(p, r, string(raw))
			return
		}
		kind := "Form"
		if m.SchemaVersion == 2 {
			kind = "Dashboard"
		}
		items := []string{kind + " · " + m.Name, "Menu · " + m.Menu}
		if missing := w.mods.builder.missing; z.fromBuilder && missing != nil {
			items = append(items, missing.saveSummary(m.ID))
		}
		if slot, ok := contribution(w.mods.builder.reviewPane); z.fromBuilder && ok {
			items = append(items, "Review "+slot.Label+" binding after save")
		}
		if z.placement != 0 {
			items = append(items, placements[z.placement]+" "+z.neighbor)
		}
		if m.SchemaVersion == 2 {
			review := w.reviewDependencies(m)
			items = append(items, review.warnings...)
			if z.fromBuilder && len(review.warnings) > 0 {
				items = append(items, "^R Repair links")
			}
			items = append(items, review.dashboardReviewDetails(m)...)
		} else {
			items = append(items, formReviewDetails(m)...)
		}
		items = append(items, "", "Save to")
		path := filepath.Join(z.folder, m.ID, "mod.json")
		items = append(items, wrapSavePath(clean(path), r.w-4)...)
		if !z.fromBuilder {
			items = append(items, "", "Manifest", string(raw))
		}
		w.designLines(p, r, strings.Join(items, "\n"))
	case 4:
		p.line(r, 3, placements[z.placement]+"   ↑ ↓", p.Text, p.Canvas, true)
		if z.placement != 0 {
			p.entry(rect{r.x, r.y + 5, r.w, 1}, "Item", w.query, "Existing label…", true)
		}
	default:
		hints := []string{"Name your Mod…", "", "Path to folder…", "Menu name…"}
		desc := []string{"Choose a name for the command and pane.", "", "Creates " + modID(z.name) + "/mod.json here. Ferro remembers this folder for your next Mod.", "Type a new menu or use ↑ ↓ to pick one."}
		p.entry(rect{r.x, r.y + 3, r.w, 1}, label, w.query, hints[z.step], true)
		for i, l := range wrap(desc[z.step], r.w-4) {
			p.line(r, 5+i, l, p.Muted, p.Canvas, false)
		}
	}
}
