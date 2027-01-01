package studio

import "strings"

// A follow-up editor sends plain text directly. Recognize local entry points
// without opening a menu, consuming a draft or starting a design request.
func (w *workspace) localDashboardRequest(text string) bool {
	if _, matched := themeRequest(text); matched {
		return true
	}
	if _, matched, _ := parseMetricRollup(text); matched {
		return true
	}
	if _, matched, _ := parseChecklistAppend(text); matched {
		return true
	}
	if _, matched, _ := parseChecklistBoard(text); matched {
		return true
	}
	if _, _, matched, _ := parseTableAppend(text); matched {
		return true
	}
	if _, matched, _ := parseReplyTable(text); matched {
		return true
	}
	if _, matched, _ := parseTablePaste(text); matched {
		return true
	}
	if _, matched, _ := parseTableSearch(text); matched {
		return true
	}
	if _, _, matched, _ := parseTaskHandoff(text); matched {
		return true
	}
	if boardPickerRequest.MatchString(strings.TrimSpace(text)) {
		return true
	}
	if _, matched, _ := parseTaskBrowser(text); matched {
		return true
	}
	if _, matched, _ := parseComparisonQuestion(text); matched {
		return true
	}
	if _, _, matched, _ := parseModConsent(text); matched {
		return true
	}
	if _, matched, _ := parseModDiagnosis(text); matched {
		return true
	}
	if _, _, matched, _ := parseModActivation(text); matched {
		return true
	}
	text = strings.TrimSpace(text)
	if moveMenuRequest(text) || shortcutRequest.MatchString(text) {
		return true
	}
	if _, matched, _ := parseWorkflowHistory(text); matched {
		return true
	}
	if _, matched, _ := parseDashboardHistory(text); matched {
		return true
	}
	if _, matched, _ := parseWorkflowOpen(text); matched {
		return true
	}
	if _, matched, _ := parseRecoverMod(text); matched {
		return true
	}
	if _, matched := chatFixIntent(text); matched {
		return true
	}
	if _, matched, _ := parseRepairMod(text); matched {
		return true
	}
	if _, _, matched := w.savedInstruction(text, workflowInstructionStart); matched {
		return true
	}
	if _, _, matched := w.dashboardInstruction(text); matched {
		return true
	}
	if openBesideRequest(text) || isChatMoveUndo(text) || chatStackPhrase.MatchString(strings.TrimSpace(text)) || modDockStart.MatchString(strings.TrimSpace(text)) || namedDockPhrase.MatchString(strings.TrimSpace(text)) {
		return true
	}
	if _, matched := parseChatDock(text); matched {
		return true
	}
	if _, matched, _ := parseLayoutPreview(text); matched {
		return true
	}
	if _, _, _, matched, _ := parseLayoutRepair(text); matched {
		return true
	}
	if _, matched, _ := parseLayoutInspect(text); matched {
		return true
	}
	if _, _, matched, _ := parseLayoutImport(text); matched {
		return true
	}
	if _, _, matched, _ := parseLayoutExport(text); matched {
		return true
	}
	if _, matched, _ := parseLayoutOpen(text); matched {
		return true
	}
	if _, matched := parseLayoutSave(text); matched {
		return true
	}
	if _, matched, _ := parseFormRestore(text); matched {
		return true
	}
	if _, matched := starterFormRequest(text); matched || starterChoicePhrase.MatchString(strings.TrimSpace(text)) || textWorkflowStart.MatchString(strings.TrimSpace(text)) || namedStarterPhrase.MatchString(text) {
		return true
	}
	if _, _, matched, _ := parsePaneRequest(text); matched {
		return true
	}
	if matched, _ := parseStatusEdit(text); matched {
		return true
	}
	if _, matched, _ := parseStatusCreation(text); matched {
		return true
	}
	if _, matched, _ := parseStatusRequest(text); matched {
		return true
	}
	// Malformed file requests can contain private paths too.
	if _, _, matched, _ := parseWorkflowExport(text); matched {
		return true
	}
	if _, matched, _ := parseWorkflowImport(text); matched {
		return true
	}
	if _, matched := parseTemplateRequest(text); matched {
		return true
	}
	named := strings.TrimSuffix(text, ".")
	return namedTemplateStart.MatchString(strings.TrimSpace(text)) || previewStarterStart.MatchString(strings.TrimSpace(text)) || createMissingStart.MatchString(strings.TrimSpace(text)) || dependencyStart.MatchString(strings.TrimSpace(text)) || dashboardUsageStart.MatchString(strings.TrimSpace(text)) || linkHealthRequest(text) || dashboardLauncherRequest(text) || workflowLauncherRequest(text) || workflowRequest(text) || agentStatusQuestion(text) || pausedModsRequest(text) || paneGuideRequest.MatchString(text) ||
		isNewExplorerReplacement(text) || requestedDashboardStarter(text) != "" ||
		dashboardRestoreStart.MatchString(named) ||
		dashboardInspectStart.MatchString(named) ||
		modCopyStart.MatchString(named) ||
		w.guideFor(text) != "" || text == formGuideCommand || w.dashboardLibraryRequest(text) || w.workflowLibraryRequest(text) || w.templateRequest(text) ||
		dashboardEntryIntent.MatchString(text) || buildIntent.MatchString(text) ||
		createIntent.MatchString(text) || w.savedEditRequest(text)
}
