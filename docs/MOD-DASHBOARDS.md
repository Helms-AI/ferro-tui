# Dashboard Mods

While a dashboard preview has focus, type to continue your instruction at the current cursor. Visible tab shortcuts still switch tabs. If the first letter matches a shortcut, press **Tab** before typing. Pasting puts text in the instruction and never activates a shortcut or submits the request. If a paste exceeds the 16,384-character input limit, Ferro keeps the portion that fits and shows a warning. Review the end of the text before continuing.

## Explore what Ferro can build

Ask **What can dashboard Mods do?** in Chat or enter `/mod capabilities`. The guide works offline. Filter by label or ID. Press **Tab** for an editable local preview of the highlighted item, or **Enter** to put a request in Chat. For example, filter by **tabs** and press Tab to try the Git and Checks views. Preview buttons and links are inactive. If you already have a Mod named Capabilities, the slash command still opens it. Use the question to open the guide.

Press **Ctrl+T** to mark a metric. Use **Ctrl+U** to clear the search and find another. Marks stay in selection order until you leave the guide. **Tab** previews the marked set and **Enter** drafts the request. Press **Ctrl+T** again to remove a mark.

Try **Build a dashboard showing Git branch, last test and running agents**. Name two or more distinct metrics by guide label or binding ID, separated by commas or “and”. The local preview keeps your order. Try **Add the file count** and press **Ctrl+Z** to undo that edit. Changes stay in the draft until you review saving.

Search for **Last test** or `run.test`. Press **Enter** to put an example in the composer. Edit it to say **Build a dashboard showing the last test result and a button to run tests.** Press **Enter** again to review the design request with your chosen agent. Browsing and drafting send nothing. **Esc** closes the guide.

The host supplies the same schema, component types, live metrics and reviewable actions to the guide, design prompt and validator. A metric shows the most recent observation. A button requests an operation and still follows the normal review policy.

## Start with a local template

Ask **Show me dashboard templates** or enter `/mod templates`. If a Mod already owns that name, use the question. Choose an example and press **Enter** to preview it locally. The preview can display live metrics, and its buttons cannot run commands.

| Template | Contents |
| --- | --- |
| Project Pulse | Latest build and test results plus a test button |
| Tool Readiness | Available tools and the project’s Ferro file count |
| Quality Checks | Check, test and build results with corresponding buttons |
| Git dashboard | Current branch, Git operation and last check and test results |
| Agent monitor | Running requests, activity and the agent picker |
| Mod health | Ready, paused and disabled counts plus the paused list |
| Test monitor | Latest test result, Runs and a test button |
| Project board | Work, Agents and Checks tabs |
| Project explorer | Project files, Git status and Runs |
| Workspace launcher | Six editable shortcuts to local tools |

Press **Tab** and type **Keep it under Quality**. Press **Enter** to review the destination and manifest, then confirm to register the Mod. You can also press **Ctrl+S** to review a save directly. This works offline. With an agent, try **Group the results into tabs** before saving and review the design request. Changes to saved copies leave the bundled originals intact.

To choose a name and design together, ask **Create a dashboard called Ops using template git-dashboard**. Use an exact built-in ID or a full title such as **Git dashboard**. Saved Mods with similar names stay separate. Refine the preview in Ask, undo changes with Ctrl+Z and review with Ctrl+S.

Run `ferro-tui mod dashboard-starters` for bundled designs and local Chat prompts. Add `--json` for catalog version 1, the dashboard schema, stable IDs, titles, prompts and `supplies_metrics`. The last field tells you whether a design provides metrics for another dashboard. Use **Preview dashboard template Project Pulse** or **Preview dashboard template project-pulse** for a local, editable preview.

## Inspect a template

In **Dashboard templates** or **File templates**, highlight a row and press **Tab**. Inspect the actions that need approval, navigation targets, metrics and local dependency warnings, including items in inactive tabs. The summary uses the catalog at inspection time. It does not execute actions or display live readings. Scroll with the arrows or Page Up and Page Down.

Press **Esc** to return to the same row and search, then **Enter** to preview. The file picker keeps the designs it originally loaded. Reopen the file to load edits you made elsewhere.

## Start a named dashboard

Ask **Create a dashboard called My desk from a template**. Type part of a title or ID to search the built-in designs and your eligible saved dashboards together. Each saved row shows its ID. Press **Enter** to preview a copy under the new name, then **Ctrl+S** to review. Press **Esc** in the picker to keep your original request.

Press **Tab** to mark a design. Clear the search with **Ctrl+U** and mark another. Press **Enter** to combine two to four compatible designs as tabs in mark order. Try the built-in Git dashboard and a saved dashboard called Desk. A single mark previews just that design, even after filtering. Press **Tab** again on a marked row to remove it. Dependency repair still uses a single template.

Press **Ctrl+R** to review marked items across searches, including when the current search has no matches. Use **↑↓** to select, **←→** to reorder and **Tab** to remove. **Esc** returns to the same search with the new order. **Enter** continues to preview or, for pack exports, the destination field. The same controls apply to workflow and dashboard launchers.

If a marked dashboard has changed or two designs conflict, Ferro opens the review with the affected row selected. For example, Test monitor and Project explorer both link to Runs. Press **Tab** to remove one, then **Enter** to preview the remaining designs. **Esc** returns to your search to choose a replacement.

The copy keeps the view, including any links, and derives its commands from the buttons. The original keeps its registration, menu placement, shortcut and permissions. If the selected source or your message changes while the picker is open, reopen it to use the new version.

## Build a workspace launcher

Ask **Build a workspace launcher** or choose **Workspace launcher** from **Show Mod commands**. The draft has links to Saved layouts, Preview theme, Saved dashboards, Saved workflows, Project files and Agent activity. Previewing it opens none of them.

Press **Tab** and type **Remove the link to Agent activity**. Try **Add a link to theme Cobalt** to include a specific palette. Use **Ctrl+Z** and **Ctrl+Y** to compare revisions. Type **Keep as My desk** and review the destinations before saving. Activating a saved link opens its host screen. You still choose whether to apply a palette or switch layouts.

The review lists each available destination once, where it first appears in the draft, including links inside tabs. When you add a section, Ferro reports the first duplicate it encounters in the incoming section and preserves the current draft and redo history.

## Create a project board

Say `Build a project management workspace` or select **Project board** from `Show Mod commands`. This local dashboard starts with three tabs. **w** opens Work with the Git branch and saved workflows. **a** shows agent activity and a shortcut to ask agents. **c** shows check, test and build status with a Runs link and a test button.

Press **Tab** to edit the draft and type `Add task Review API`. Use **Ctrl+S** to inspect and register the board. Preview actions are inactive. On the saved board, opening a question and submitting it are separate steps. Running tests requires approval.

## Track tasks on a dashboard

Ask **What can I build with Mods?** or type `/mod contracts` for a searchable version guide. Select **Tasks** and press Enter to stage **Show project boards**. Press Enter again to browse eligible boards. Esc from the guide keeps the original request. If a Mod already uses the name Contracts, the question still opens the built-in guide.

Run `ferro-tui mod contracts` for a version summary and commands to inspect each contract. Use `ferro-tui mod contracts --json` for one offline snapshot. Catalog version 1 groups `dashboard`, `form`, `panes`, `tasks`, `dashboard_pack`, `workflow_template` and `themes`. Each retains its own schema or version. The ordered `metrics` entries map binding IDs to display titles and discovery labels. These describe host support only. They include no current readings, installed Mod names, project files or permissions.

Run `ferro-tui mod task-capabilities` to inspect the supported Tasks table and matching statuses for each destination. Add `--json` for version 1 of the contract. The output describes the host vocabulary and reads no personal boards. Dashboard design instructions use this mapping so a provider can generate compatible task links.

If an imported table has inconsistent capitalization or spacing, try **Diagnose Mod Desk**. Press **t** to preview a suggested correction or say **Edit dashboard Desk: Repair task table**. Only headings and known statuses change. Task titles remain intact. Unknown statuses require a decision about the row, and ambiguous tables remain unchanged. Press Ctrl+Z to undo the repair or Ctrl+S to review saving.

For an unfamiliar status, choose its meaning explicitly. Try **Edit dashboard Desk: Map task status "Blocked" to "To do"**. The change applies to all exact matches. Case and spaces inside quotes matter. Choose **To do**, **In progress** or **Done** as the destination. Each mapping can be undone separately. Map remaining custom statuses before opening a filtered task list.

Open a dashboard draft, then type `Add task Review API`. Follow with `Start task Review API`, `Complete task Review API` or `Reopen task Review API`. Quote titles that include conjunctions, for example `Add task "Review API and CI"`. A dashboard can have one **Tasks** table with up to 32 distinct task names. Ferro creates the table on the first tab if needed.

Long task names wrap within their column. Very narrow tables stack the fields in each row. Scroll to read additional rows.

These are local status edits. Starting a task does not start a command or delegate work. Use Ctrl+Z and Ctrl+Y to review changes, then Ctrl+S to save. Task names and statuses become part of the manifest and its exports. Keep sensitive information out of task names.

## Add a metric without an agent

Open the Tool Readiness template, switch to the instruction field with **Tab** and say **Add the last test result**. The builder adds a live metric at the end of the preview. It uses the latest available result and never starts a test. Say **Undo** or **Redo** to compare. Use **Ctrl+S** when you want to review a save.

Other local requests include **Add the file count**, **Add tool readiness**, **Add build status**, **Add the latest check result** and **Add run.test**. These work in dashboard drafts. A duplicate, including one inside another tab, leaves your draft and undo history untouched. Requests that also change the layout or ask for multiple edits go through the usual provider review when an agent is available.

## Arrange the metrics

Open Project Pulse and say **Stack the metrics** in the builder. To reverse the arrangement, say **Put the metrics side by side**. This changes the preview locally. Review the result before saving. The builder keeps buttons and text in order and keeps metrics inside their original sections.

For a narrower dashboard, say **Make this dashboard more compact**. Ferro pairs neighboring metrics in rows of two, leaving a single last metric on its own. The change stays local. Press Ctrl+Z to undo it or Ctrl+Y to redo it. Pairs stack automatically when the pane is too narrow.

A horizontal row needs room for all its metrics. When the preview says **Stacked to fit this pane**, widen the terminal to see the requested arrangement. The dashboard keeps the horizontal setting.

## Combine dashboard templates

Open Project Pulse from **Show me dashboard templates**, press **Tab** and type **Add Tool Readiness as a section**. The preview now includes the tool and file counts beneath the build and test results. Say **Undo** to remove the whole section or **Redo** to put it back.

Ferro copies the selected template into a named group. It creates no dependency on another installation. Adding Quality Checks can introduce buttons. Review them before saving. Previewing a button never runs its command. A duplicate section or a composition that exceeds dashboard limits leaves the previous draft in place.

To keep later edits, say **Remove section Tool Readiness**. Quote names with punctuation, as in **Remove section "Build and Test"**. Ferro removes one uniquely named group and keeps buttons used elsewhere. A group cannot be the only item in its container. Undo restores the removed section.

If you remove a neighboring tab, the preview keeps the current tab open through undo and redo. Use unique tab names. When the selected heading disappears or becomes ambiguous, Ferro resets that strip.

## Design and refine

In Chat, try **Build a project dashboard with file count, last check and a Check project button.** Review the request and press **Enter** to send it. As complete components arrive, Ferro can preview them beside Chat. Preview buttons never run commands.

Press **Tab** to switch between the preview and your instructions. Try **Put the metrics side by side**. The next request includes the current title and component definitions, including static text and table contents. Ferro leaves out chat history, resolved metric values and registration details. Keep sensitive information out of the design.

Only a complete, valid reply enters draft history. **Ctrl+Z** and **Ctrl+Y** undo and redo revisions. **Ctrl+S** or **Keep it under Quality** opens a separate save review. Confirm to register the Mod and open its pane. Enabling the saved Mod in Chat is a [separate choice](CHAT-MODS.md).

## Edit the dashboard in front of you

Editing with **/** keeps the current dashboard tab and any nested selections. Switching tabs in the preview leaves the live pane in place. The untouched dashboard is marked **Original**. Esc from the instruction field closes it directly. If you typed a request or made an edit, Ferro still asks before discarding it.

Focus an installed dashboard and press **/** when the footer shows **Edit with Chat**. This also works when a dashboard replaces a built-in pane. Type **Make this more compact** or **Add the last test result beside the build status**. Press **Enter** to inspect what would be shared. Your main Chat draft stays separate.

Offline, press **/** when the footer shows **Edit locally** or choose **F9 → Manage → Edit locally**. You can also enter `/mod edit Project Pulse` in Chat. Say **Add the file count** to update a saved Project Pulse dashboard. Local edits, undo and redo work without a provider. More complex instructions remain editable until you connect an agent.

Compare the preview with the current dashboard and press **Ctrl+S** to review the change. Confirming an edit to a replacement dashboard updates that pane in place. If its registration or binding changes before confirmation, reopen the dashboard before editing. Use **F9 → Manage → Restore previous version** to roll back a saved edit when available.

## Try a manifest

Save this as `project-pulse/mod.json` and choose **F9 → Load from folder**. Select the `project-pulse` folder and open **Quality → Project Pulse**.

```json
{
  "schema_version": 2,
  "id": "project-pulse",
  "name": "Project Pulse",
  "menu": "Quality",
  "title": "Project Pulse",
  "view": [
    {
      "kind": "group",
      "value": "horizontal",
      "children": [
        {"kind": "metric", "binding": "workspace.files"},
        {"kind": "metric", "binding": "run.check"}
      ]
    },
    {"kind": "button", "action": "check"}
  ],
  "commands": [
    {"id": "check", "label": "Check project", "action": "check"}
  ]
}
```

Use **↑/↓** to select buttons or tab strips, **←/→** to switch tabs and **Enter** to activate the selected button. Horizontal groups stack in narrow panes. **Ctrl+E** opens the manifest editor. **Ctrl+S** saves and reloads it. Changing the source resets the pane's interaction state and requires a fresh Chat opt-in.

## Schema version 2

Use the [standard Mod identity and menu rules](MODS-FORMAT.md). Supply a nonempty `title` up to 80 bytes. Omit `fields` and `submit`. Keep the entire UTF-8 manifest within 16 KiB, including the host's two-space formatted version and final newline.

The `view` array holds 1–64 components across the entire tree, up to six levels deep. Each component requires `kind` and may have a single-line `label` up to 80 bytes.

| Kind | Properties |
| --- | --- |
| `group` | Nonempty `children`. Optional `value` is `vertical` (default) or `horizontal`. |
| `tabs` | `children` contains 1–8 groups, each with a nonempty `label`. |
| `text` | A nonempty, single-line `value` up to 512 bytes. |
| `metric` | One read-only `binding` from the list below. |
| `list` | `rows` contains 1–32 single-cell arrays, such as `[["Plan"],["Ship"]]`. |
| `table` | `columns` contains 1–8 nonempty names up to 80 bytes each. Supply 1–32 `rows` of matching width. |
| `navigate` | Set `value` to `mods.paused`, `dashboards.saved`, `agents.menu`, `workflows.saved`, `runs.menu`, `agents.status`, `agents.ask`, `tasks.local`, `tasks.open`, `tasks.active`, `tasks.pending`, `tasks.completed`, `tables.local`, `project.files`, `themes.preview`, `layouts.saved`, `theme:<id>`, `dashboard:<id>` or `workflow:<id>`. Ferro supplies the label. |
| `button` | One `action` from the command table below. |

List and table cells are single-line strings up to 160 bytes each.

### Metrics

Tab labels share the available width. When they cannot fit together, use the arrows beside the active label or the left and right keys on the strip. Widen the pane to see the other labels again.

Ask **Create a dashboard called Ops with tabs Git dashboard and Agent monitor** to preview two to four compatible built-in designs. Use full names or IDs, separating more than two with commas. Tab labels follow the requested order. Ctrl+Z returns to the first design named Ops, Ctrl+Y restores the other tabs, and Ctrl+S opens save review. Duplicate or incompatible templates leave the request in Chat for correction.

Use **Create a dashboard called Ops with tabs from saved dashboards Desk and Pulse** to combine two to four enabled local dashboards without existing tabs. Select by registered name or exact ID. Each tab uses the original dashboard title. Ferro copies the views into an independent draft. Later edits to the sources stay separate. Shortcuts for opening the original Mods and provider permissions stay with those Mods.

To combine dashboards into tabs, start with **Build a Git dashboard**, press Tab to focus Ask, then say **Add Agent monitor as a tab**. The original view becomes the first tab. The preview selects the new tab. You can also say **Add saved dashboard Quality as a tab** or **Add pack template "QA" as a tab** while editing an imported pack. Each edit copies the design into this draft. Changes to the source stay separate. Ctrl+Z undoes the whole addition.

If a tab label is too long, say **Rename tab Git dashboard to Git** or **Rename this tab to CI**. The tab keeps its content and shortcut. The new label must be distinct from other tabs and sections.

In the builder, say **Set shortcut g for tab Git dashboard** or **Clear shortcut for this tab**. Use one lowercase letter that no other tab uses, including nested tabs. Press Tab to focus the preview and try the new letter. Press Ctrl+Z to undo.

With a single top-level tab bar, say **Move tab Agent monitor first** or **Move this tab left** in the builder. You can also move right or last. The preview follows the moved tab and its shortcut. To change the default tab of a saved dashboard, ask **Edit dashboard Git dashboard: Move tab Test monitor first** and review the change with Ctrl+S.

To add a component to a specific tab, say **Add the file count to this tab** after selecting it in the preview. You can name a tab directly with **Add a build button to tab Checks** or **Add a link to workflow brief to tab Agent monitor**. The preview switches to the edited tab. These edits reject duplicate controls anywhere in the dashboard.

Ask **Build a test monitor** or **Add a panel showing failing tests**. The panel shows the latest public test run outcome for this workspace. It reports the suite status only. Choose **Runs** for recent reports or **Run tests** to review a new run. Previews cannot start tests. Add the same history link elsewhere with **Add a link to Runs**.

Ask “Build a Mod health dashboard” for a local preview. To add one count to a saved dashboard, try “Edit dashboard Pulse: Add paused Mods”. Ask “Which Mods are paused?” to find a specific registration.

- `mods.ready`, `mods.paused` and `mods.disabled` count registrations from the last successful scan. A broken manifest or one or more failed provider bindings count as one paused Mod. Intentionally disabled Mods count only as disabled. A failed scan marks prior counts stale.
- `agents.running` summarizes active and stopping Chat and side agent requests.
- `agents.activity` groups those requests by their current public work phase. Try **Add agent activity** in a dashboard draft.
- `workspace.files` shows the last local Ferro file count, capped at 2,000+.
- `git.branch` displays the branch observed at the selected repository root. Detached checkouts show **Detached HEAD** without a commit hash. Unrecognized layouts show **Unavailable**.
- `git.operation` shows a local operation such as **Rebase** or **Cherry-pick**. **No operation** means no supported marker was found. There may still be uncommitted changes. **Unavailable** means Ferro could not determine the operation. Press Ctrl+L to refresh. Only the binding name goes into dashboard design requests.
- `tools.ready` counts distinct available programs among the built-in tools.
- `run.check`, `run.test` and `run.build` show the last recorded outcome for each action.

Bindings expose no paths, logs, prompts or private tools. Viewing a metric never launches a run. Missing observations show **No result**. Observations become **Stale** after five minutes or when a recorded run predates the current revision.

### Local navigation

In **/mod capabilities**, search for **Link**. Enter stages an example such as “Build a dashboard with a link to Paused Mods.” Press Enter again to open an offline preview. You can add more components before saving. When adding a saved or bundled section, Ferro checks that its links do not repeat a destination already on the dashboard or inside the new section.

Ask “Edit dashboard Pulse: Add a link to Paused Mods” or “Edit dashboard Pulse: Add a link to Saved dashboards”. In the preview, try “Remove the link to Paused Mods”. Each change supports undo and redo. Ferro keeps one link per destination when adding and leaves ambiguous links or the only child of a group in place. Press Ctrl+S to review before saving.

Ask **Edit dashboard Quality: Add a link to Saved workflows** using the registered name of your dashboard. After reviewing and saving, press Enter on **Saved workflows** or click it to browse the workflow library. Choose a form to open it. Navigation never submits a form or sends its contents. The link is inactive in previews.

Ask **What does dashboard Desk depend on?** or **Show dependencies for dashboard Desk**. Search the local catalog snapshot by target ID, type or status. Press Enter to see which dashboards use that target, even when it is missing. Esc restores the previous search. A shared metric source and a link to the same dashboard have separate compatibility checks.

Press **Tab** on a ready dashboard or shared metric source to inspect its own dependencies without opening the pane. Esc steps back through your searches. Ferro stops at a repeated dashboard or a path of 12 dashboards. If a file changes, ask again to inspect its new revision.

To start directly with a bundled design, ask **Create missing workflow release-gate for dashboard Desk using template Mission planning**. Use the full template name. Quote dashboard names containing “using template”. The preview still needs review before registration. Omit the template clause to browse saved and bundled options.

Try **Create missing workflow release-gate for dashboard Desk** or **Create missing dashboard pulse for dashboard Desk**. Ferro checks that Desk references the exact missing target, then opens the template picker. If a dashboard is both a link and a metric source, choose a template with metrics.

If the dashboard changes or the target appears during review, a warning stays above both the summary and JSON. Press **Esc** to recover your draft.

Save review names the referring dashboard. Ferro checks the owner and missing target again before writing. If either changes, Esc returns to your preview. An explicit **Keep as** with a different ID creates an independent Mod and leaves the original link unresolved.

If the target is missing, **Ctrl+N** starts a new Mod from a template using the missing ID. A shared metric source needs a template with its own metrics. Esc returns to your filter. Ctrl+S opens save review from the preview. The referring dashboard stays unchanged.

On a broken dependency, press **Ctrl+R** to search compatible replacements. Esc returns to your filtered list. Enter opens an editable preview. Use Ctrl+Z to undo the replacement or Ctrl+S to review the save.

Save review checks dashboard and workflow links and shared metric sources against the local catalog. Missing, disabled or incompatible targets appear above the details. You can still save a portable design or press Esc to fix it first. Activation checks the files again.

In the builder, ask **Fix broken links**. Or start in Chat with **Edit dashboard Desk: Repair broken links**. Choose a link and a compatible local replacement with the arrow keys and Enter or click a row. Type any part of a replacement name or ID to narrow the list. Spaces combine search terms. Ctrl+U clears the search. Esc backs out, Ctrl+Z undoes the change and Ctrl+S opens save review. Nothing opens or runs during repair.

When saving a new dashboard from the builder, press **Ctrl+R** at a dependency warning to repair a link. The picker returns to the same review with your name, folder and menu placement intact. You can also use Ctrl+R while inspecting JSON. Press Esc to back out to the draft and Ctrl+Z to undo a replacement before saving.

You can use a saved name instead of looking up an ID. Try **Build a dashboard with a link to saved workflow Weekly Review** or **Build a dashboard with a link to saved dashboard Project Pulse**. While editing, say **Add a link to saved workflow Weekly Review to tab Checks** or **Remove the link to saved workflow Weekly Review**. Ferro checks the local registration and file, then stores only the ID. If names collide, use the exact ID.

To open a specific form, ask **Edit dashboard Quality: Add a link to workflow release-gate**. Use the exact ID from Saved workflows. This adds `{"kind":"navigate","value":"workflow:release-gate"}`. Press Enter on the saved link to open or refocus the form. If the form is already in Status, the link focuses it without copying its answers. An open standalone workflow takes priority if both are present. The dashboard still works if the workflow is missing. Ferro shows **Unavailable** until a unique enabled render-only form with that ID supports the selected provider. It checks both files again on activation. Say **Remove the link to workflow release-gate** during editing to remove just the reference.

Try **Build a dashboard with a link to my Status form** or **Add a link to my Status form to tab Checks** while editing a Project board. Ferro uses the current form ID. Later changes to your Status binding leave the shortcut pointing to the original form. Remove it by workflow ID if you have switched forms.

Ask **Diagnose Mod Quality** to check every linked workflow against the latest scan. If a workflow moved to a new ID, use **Edit dashboard Quality: Replace workflow link old-gate with release-gate**. This keeps the link in its original tab or group. Undo with **Ctrl+Z** or review with **Ctrl+S**. A replacement can reference a workflow that is still missing. Check the status after saving.

Try `Build a dashboard with a link to Ask agents.` and then `Add a link to Agent activity`. The activity view (`agents.status`) shows live phases and elapsed time without conversation text. In a standalone dashboard, **Ask agents** (`agents.ask`) opens an empty comparison with idle recipients selected. It requires the built-in Comparison pane. The dashboard cannot supply recipients, context or a prompt. Enter a question, review it and approve before sending.

The Mod health template includes `{"kind":"navigate","value":"mods.paused"}`. Save it, then press Enter on **Paused Mods** or click the row to inspect registrations. Use `dashboards.saved` to open **Saved dashboards**. Say **Add a link to Agents** for the `agents.menu` destination. The preview is inert. Menu navigation opens a local picker and adds no executable commands. Paths, URLs and custom labels are invalid.

### Commands

Ask “Edit dashboard Pulse: Add a Build project button”. You can also ask for **Check project** or **Run tests**. In the draft, try “Remove the Test button”. Ferro identifies each button by its action and refuses ambiguous removals. The preview cannot run the command. Use **Ctrl+S** to review the changes. Saving does not approve a future run.

The builder generates `commands` automatically. When editing by hand, include each distinct button action once, in first appearance order through the tree, including inactive tabs. Use these exact values even if a button has its own label.

| Button action | Command ID and action | Command label |
| --- | --- | --- |
| `check` | `check` | `Check project` |
| `test` | `test` | `Run tests` |
| `build` | `build` | `Build project` |

Omit `template` when buttons are present. For a display-only dashboard use `"template": "Dashboard"` and `"commands": [{"id":"show","label":"Show","action":"render"}]`.

Dashboard buttons use the host's existing availability and approval rules. Custom programs, arguments and executable digests are unsupported.

## Customize a pane

When a button cannot show its full action name, widen the pane to enable it. Preview and unavailable buttons wrap their status and remain inactive.

Open **F5 → Pane bindings** and choose Project, Source, Chat, Comparison, Status, Review, Tools, Output or Dashboard. Choose an installed dashboard, disable the pane, or restore its built-in renderer. The choice applies to that pane type across layouts. Dashboard refers to the panel panes in generated layouts. Ferro keeps the original layout intact and saves the binding locally. A missing or disabled replacement shows a recovery hint. A different file with the same Mod ID cannot take its place.

The replacement receives no tool output, private commands or diagnostic contents. Run history remains available in F7. Restore the built-in Output pane to browse its original report and diagnostics.

Ask the builder to accent a heading or give a tab a shortcut. Text and named groups support a theme-relative `tone` of `default`, `accent` or `muted`. Each group directly under `tabs` can set a unique lowercase `shortcut` such as `g`. Press the letter while the pane has focus and the tab strip is visible. Shortcuts only select tabs.


## Revise an installed Mod

For a registered dashboard, type **Edit dashboard Alpha**. To open the preview with an edit already applied, try **Edit dashboard Alpha: Add Git operation**. Press Ctrl+Z to undo it or Ctrl+S to review the change before saving. Instructions that need an agent stay in the builder for review. Use the registered name or ID. An unknown name with a colon stays local.

Type `/mod edit Project Pulse` or use **F9 → Manage → Edit with Chat**. Dashboards and single-command render forms support conversational revisions. Review the design request before sending. Use **Ctrl+Z** and **Ctrl+Y** to compare revisions, then **Ctrl+S** to inspect the diff. Confirm once to update the registered file. If another editor changed it, reopen the Mod first.

The Mod keeps its ID, name and menu. To roll back during this session, use **Restore** in F9. Both editing and restoring clear Chat permission. Enable it again only after reviewing the saved version.

**F5** also offers Chat spacing, Settings style and Diagnostics style. Replacing a conversation pane preserves its draft. Restore the built-in pane to continue typing. The host retains control of approvals, provider choices and the F6 review menu.

## Try a full conversation

1. In Chat, type **Build Project Pulse beside Chat.** Add the facts you want, such as file count and the last check. Inspect the request, then press Enter to send it.
2. Ask for **a Tests metric next to the check result**. The builder summarizes the change. Use **Undo that** and **Redo that** to compare. Compatible tab groups keep their selection and scroll position. Renaming or reordering tabs resets that selection.
3. Type **Keep it under Quality** and review the destination before saving. The panel opens in the current workspace. Use **Ctrl+P → Save layout as** to keep the arrangement.
4. Type **Change my saved panel** to reopen a single editable dashboard. If several panels match, specify one with **/mod edit project-pulse**.

In **F5 → Agent list**, choose whether to show each provider's configured model beside its status. The host still owns provider selection, permissions and approval prompts. Replacing a pane changes its displayed content. It cannot install new executable code or replace these safeguards.

## Performance checks

From `hosts/terminal`, run `FERRO_TUI_CAPACITY=1 go test -count=1 -v ./internal/studio -run '^TestModCapacity$'` to measure a simulated terminal through the screen update. The test exercises typing with streaming Chat and command progress, then draft rendering. It reports catalog registration, rescan, heap deltas and filtering at 100 and 1,000 Mods. Model latency and terminal transport are outside the frame budgets. The regular test suite also runs 100 edit and rollback cycles.

## Fix an unsupported component

If the design uses an unknown component, metric or button action, Ferro shows its position and the choices the host supports. For example, `view[0].children[1].binding` means the metric on the second child of the first component. Indices start at zero.

In the builder, revise the instruction to say **Use run.test for the last test result**. Review the new request before sending it. The rejected design stays out of the retry, and the last valid preview remains available.

For an installed Mod, open **F9 → Manage → View details** on the paused entry to read its own error. Scroll for the manifest path. Press **Esc** to return to that Mod and choose **Edit Mod** when available. The global Mod activity view still lists all registrations.

## Copy a saved dashboard

Ask “Copy dashboard Pulse as Release Pulse” in Chat or choose **Copy dashboard** in Manage Mod and enter a name. Use the exact Mod ID if several names match. The source must be enabled and available to the selected agent. This also works offline for dashboards available offline.

The builder previews an independent draft. Refine it, then press Ctrl+S to review the new registration. The original stays intact. The copy gets its own menu placement and permissions. Copying a view never runs its actions.

## Name a new dashboard before saving

In a fresh preview, press **Tab** to enter the builder conversation. Type **Keep as Release Watch** or **Save as "Build and Test"**. The review shows the new title, name, destination and file. Press Enter to create it, Ctrl+E to edit the details or Esc to return to the draft. You can also change the name with Ctrl+S then Ctrl+E.

Create **Alpha** and **Beta** from the same template. Open Alpha for editing, then ask **Add saved dashboard Beta as a section**. The copy keeps its own title. To branch from an installed dashboard, first ask **Copy dashboard Alpha as Gamma** in Chat.

## Use a saved dashboard as a section

In a dashboard preview, press Tab to focus the instruction field and ask “Add saved dashboard Pulse as a section”. Choose an enabled dashboard available to your current agent. You can use its exact Mod ID to resolve a naming conflict.

The new section is a snapshot. Its metrics stay live, but editing the source later leaves this section unchanged. Review the combined actions before saving. No Chat permission transfers. Ctrl+Z removes the whole section in one step.

## Inspect a saved dashboard

Ask “Explain dashboard Pulse” or select **Explain dashboard** from Manage Mod. Use the registered name or exact ID. Scroll the outline to see which live metrics and action buttons each group or tab contains, even for inactive tabs. Esc returns to your previous screen.

On an open dashboard, press **?** to explain the selected action, link or active tab. Esc returns to the same pane. This also works when a dashboard replaces a built-in pane.

Press ↑ or ↓ to select a component. Home and End jump to the first or last item. The selected row explains the component, including whether a button is available and requires approval. Inactive tabs are included.

When **/ Remove…** appears, press **/** to stage a removal in the dashboard editor. The preview opens to the selected item’s tab, including nested tabs. Edit the request or press Enter to preview it. Ctrl+Z undoes the preview, and Ctrl+S opens a save review. The shortcut appears for a unique button, metric, shared metric source or link with a sibling.

Browsing the outline stays local. It omits table data, text values and readings. If the dashboard changes, reopen its outline.

When **a Ask** appears, press **a** to prepare a question about the selected component. Ferro includes a public description of its purpose and any button approval requirement. Custom labels, linked Mod IDs, observations and dashboard content stay local. Edit the question and recipients, then press Enter to review before sending.

## Add a metric by its display name

In the builder, ask “Add the Tests metric” or “Add the Last test metric”. Both show the latest public test result. Neither starts a test. The same pattern works for Ferro files, Tools, Check, and Build. Use Ctrl+Z to undo.

Schema 2 keeps the same binding IDs and order. The host resolves each ID against a typed catalog shared by validation, the outline, the example picker, and the live pane. A label cannot introduce a new data source.

## Replace a live metric

In a dashboard draft, ask “Replace the Tests metric with Tools” or “Replace Last build with Last check”. Exact IDs also work, for example “Replace run.build with run.check”. Look for the old and new names in the change summary. Ctrl+Z undoes the swap and Ctrl+Y restores it.

A replacement needs one matching source and an unused target. Nested groups and action buttons keep their positions. Changes stay in the local preview until you review and save them.

## Remove a live metric

In the builder, ask “Remove the Tests metric” or “Remove run.test”. A test button in the same group stays put. Ctrl+Z brings the metric back. If removing it would leave a group, tab or dashboard empty, replace it with another metric first or revise the layout.

## Browse session history

Ask **Show history for dashboard Quality** or choose **Design history** in F9 → Manage. Pick an earlier design and press Enter to preview it. Ctrl+Z shows the current design. Ctrl+Y returns to the selected version. Ctrl+S opens a separate review before saving.

The catalog remembers up to three distinct earlier designs per dashboard and up to 64 across workflows and dashboards in memory. It skips unchanged scans and invalid intermediate edits. Old entries can expire. No history file is created. Disabling or unregistering the dashboard clears its design history after a scan.

## Preview a previous design

After saving a change, ask “Restore dashboard Pulse” in Chat. Ferro opens the last valid design from this session in the builder. The current dashboard stays installed. Press Ctrl+Z to compare with the current design, then Ctrl+Y to return to the previous one.

Press Ctrl+S to review the changes and confirm to apply them. Saving keeps the current Mod ID, name and menu placement and clears Chat permission. This restores the view and title only. For a full file restore, use Manage Mod in F9. Session history does not survive a restart.

## Keep dashboard requests local

Use the main Chat input to inspect, copy, restore or edit a dashboard. If you type a dashboard command while editing a queued follow-up, Ferro keeps the edit open. Press Esc to restore the queued message, then use Chat for the command.

When “Edit my saved dashboard Pulse” cannot find Pulse, the request stays in Chat with its attachment. Check the registered name in F9. Provider-assisted revisions still require review.

## Find saved dashboards

Ask “Show my dashboards” or open **F9 → Saved dashboards**. Search for part of a registered name or Mod ID, then press Enter to manage it. Selecting a result never runs a button. The list includes enabled dashboards available to the current agent. If a dashboard changes while the list is open, reopen the list to select its current version.

If the list is empty, try “Show me dashboard templates” in Chat to start a new draft.

## Open a local template file

Choose **F9 → Open template file**, enter a project-relative path, an absolute path or a path under `~/`, then press Enter. Search by title and press Enter to preview. Files are read once. Nothing is registered, run or sent to a provider. Press Ctrl+S to review saving a draft as a Mod.

Try “Open dashboard templates from docs/examples/team-dashboards.json” from this checkout. Confirm the staged path and choose **Release Watch** or **Mod operations**. The [example pack](examples/team-dashboards.json) uses format version 1 with dashboard schema 2.

In **File templates**, press **Tab** to inspect a design. If the full pack can be combined, press **Ctrl+T** to preview it with this design first. Search only changes which starting design you see. Conflicting templates outside the search still count. Esc returns to your search.

For a multi-template file, open the design you want first. Type **Add all pack templates as tabs** in the preview. Ferro keeps your current design and appends the other templates in file order. The preview selects the last tab. Conflicts leave the draft unchanged. Ctrl+Z removes the whole addition.

In a draft from a multi-template file, type **Add pack template** to search the original pack by title. Press **Enter** to add a section, **Tab** to add a tab or **Esc** to return to your instruction. Duplicate links leave the picker open for correction. Use **Ctrl+Z** and **Ctrl+Y** to undo and redo. Redo returns to the new tab if it was active when you undid the insertion.

With **Release Watch** open, type **Add pack template Mod operations as a section**. Ferro copies the design from the pack you opened, even if the file has since moved. Quote titles containing punctuation or conjunctions. Undo with Ctrl+Z or redo with Ctrl+Y. The other templates stay local to this draft. Saving the combined dashboard still requires review.

Use a regular UTF-8 file up to 16 KiB. Each template contains only a distinct title and a view. Ferro derives the commands from the view. Unsupported versions or a single invalid template stop the entire import. Legacy arrays remain supported, including one-item arrays from Export template.

```json
{
  "pack_version": 1,
  "dashboard_schema": 2,
  "templates": [
    {
      "title": "Release Watch",
      "view": [
        {"kind": "metric", "binding": "run.check"},
        {"kind": "button", "action": "test"}
      ]
    },
    {
      "title": "Mod operations",
      "view": [
        {"kind": "metric", "binding": "mods.paused"},
        {"kind": "navigate", "value": "mods.paused"}
      ]
    }
  ]
}
```

## Export a reusable template

Ask **Export a dashboard pack** to combine saved dashboards. Type to search and use **Tab** to mark or unmark. Press **Enter** to export in mark order, or use just the highlighted dashboard if nothing is marked. Choose 1–64 distinct titles that fit together within 16 KiB. An invalid combination leaves the picker open for correction.

Enter a new JSON path, then review the dashboard names, titles and destination before approving. The file includes static text, task rows and link targets. It excludes live readings, registrations and access permissions. Any change to a source cancels the pending export. Existing files stay intact. To inspect your collection, ask **Open dashboard templates from team.json**.

Review the list of local IDs before you approve an export. A link to another dashboard or workflow and a shared metric source depend on local registrations. Their IDs travel with the design, including those in inactive tabs. The receiving workspace needs matching registrations for those links to work.

Use `ferro-tui mod check-pack team.json --json` to check a file offline. The optional `local_references` field counts distinct targets across the entire file without printing their IDs or inspecting your installed Mods. A valid pack can still have missing targets. Host menus and palette IDs do not require local registrations.

Ask “Export a dashboard pack for Pulse to team.json” to create a version 1 pack with one dashboard. Review the path and format, then approve once. Check the saved file with `ferro-tui mod check-pack team.json`. The shorter “Export dashboard Pulse to team.json” and the F9 action continue to write a legacy array.

Open **F9 → Saved dashboards**, select a dashboard and choose **Export template**. Enter a new JSON file path, for example `release-views.json`. Press Enter to review and confirm the destination. Existing files stay untouched.

The file includes the dashboard title and view, including static text, list entries and table cells. Check those contents before sharing. Live readings, registration details and permissions stay local. Reopen the file from **F9 → Open template file** to start an independent draft.

## Start a template transfer from Chat

Ask “Open dashboard templates from team views.json” to fill in the local file picker or “Export dashboard Pulse to release.json” to prepare a new file. You can omit the path to enter it separately. Check the path and press Enter. Export also requires confirmation before creating the file.

These requests stay local. Esc leaves the original message available for editing. Attached content is excluded from the transfer.

## Build a Git dashboard beside Chat

Ask “Build me a Git dashboard beside Chat”. The local preview shows the branch, current Git operation and last check and test outcomes. Press Ctrl+S to review, then confirm to open the saved dashboard alongside Chat. This works offline.

The branch is read at startup and on refresh. Press Ctrl+L in the workspace after switching branches. Open the repository or linked worktree root directly. Ferro reads bounded Git metadata without running Git or searching parent directories. The template and design request contain the binding ID, with the observed branch name kept local.

### Find and update a task

Ask **Show project boards** or choose **Saved boards** in Mod commands. Search available boards by name or ID. **Show open tasks** lists boards with unfinished work. You can also ask for active, pending or completed tasks. Press Enter to open the selected list. Esc returns to the same board search and refreshes availability. From Ask agents, press Esc once to return to the filtered tasks and again to return to the boards.

Type **Show tasks on Project board** in Chat. Substitute your saved dashboard name. Filter by title or status, press Enter and choose a change. Back to tasks keeps the filter. Review the preview and use Ctrl+S to review saving. If the board changed, reopen the list. No provider is needed.

When a supported agent is available and Comparison is enabled, select **Ask agents** from the task actions. Enter your own question, choose recipients and press Enter to review. The optional task context contains its title and status. A title containing an @ sign stays plain text. Only your question can request file attachments. Changing the saved board invalidates a pending request that includes the task.

Try **Edit dashboard Desk: Add links for each task status**. Ferro adds the missing links beside Project tasks, or before the Tasks table when there is no Project tasks link. Without either, the links appear at the end of the dashboard. Existing links on other tabs stay in place. Ctrl+Z undoes the group, and Ctrl+S opens the save review.

In the dashboard editor, say **Add a link to Active tasks**. You can also link to **Open tasks**, **Pending tasks** or **Completed tasks**. Save the dashboard and select a link to search only those rows on that board. If none match, the link explains how to populate the list. Saved links show the matching task count when space permits. A zero means the board has a valid task table with no matching rows. Narrow panes, previews and unavailable tables omit the count. Removing a link leaves its tasks intact.

New Project boards include **Project tasks** on the Work tab. For an existing board, say **Add a link to Project tasks** in its editor. The schema 2 destination `tasks.local` searches only the saved dashboard that contains it. An empty board opens the new task form. On a populated board, press Tab from the task list to add another title. Press Enter for a local preview, Ctrl+Z to undo or Ctrl+S to review saving. Both standalone boards and boards replacing another pane can open a comparison from a selected row or filtered list. The built-in Comparison pane must be available. Replacing Chat with a board keeps its hidden draft separate from task questions. The link leaves unrelated Chat drafts and attachments alone.

### Search saved tables

Ask **Search tables on Project board** in Chat. Replace Project board with the name of any saved dashboard. Type part of a table label or cell value, including values from other tabs. The numbers beside each result identify the table and row in saved order. Enter opens all fields with wrapped values. Use the arrows or Page Up and Page Down to read, then Esc to return to the same search. Results stay local and do not modify the dashboard.

In a dashboard editor, try **Add a link to Search tables**. The schema 2 destination `tables.local` opens a read-only search of that saved dashboard. It does not grant access to other Mods or share records with agents.

Press **Tab** in Table search to choose a column and one of its saved values. Values match exactly, including case. The filter applies to that table and combines with your search text. Press Tab again and choose **Clear filter** to search all tables. Esc backs out of a choice without applying it.

### Create a searchable table from Markdown

Paste this whole block in Chat and press Enter.

```text
Build a searchable table called Services
| Service | Owner |
| --- | --- |
| Checkout | Core |
| Search | Data |
```

Review the preview, then press Ctrl+S to review saving. To extend an existing dashboard, paste a block starting with **Add a searchable table called Clients** in its editor. Each insertion is one undoable change. Tabbed boards place the table in the first tab. Existing Search tables links are reused.

Use simple pipe tables with up to eight columns and 32 data rows. Include a divider with at least three dashes per column. Cell text stays literal. Escaped pipes are unsupported. Invalid requests remain local for correction.

When the latest completed Chat reply contains one top-level Markdown table, type **Turn this table into a searchable Mod called Services**. Or use **Make the last table searchable** for the default name Chat table. Ferro previews just the table locally. It ignores surrounding prose and fenced code. With multiple tables, filter by column headings and press Enter to preview your choice. Esc keeps your request. The picker accepts up to 32 top-level tables per reply. The existing save review still applies.

### Turn a plan into a project board

Ask your assistant for a single Markdown checklist with one line per task. Then type **Turn this checklist into a project board called Checkout**. Ferro uses the last completed Chat reply and opens a local preview. Chat draws checked tasks with a check mark and leaves links and code intact. Checked tasks start as Done and unchecked tasks as To do. Names must be unique, up to 80 bytes each, with at most 32 tasks. Nested lists and multiline items require a simpler checklist.

Review the board before saving. The Work tab opens your task list. The Agents and Checks tabs use the same host controls as a new project board. Creating the board does not send tasks to agents or run tests.

### Discover actions for a reply

With an empty Chat draft, press **Ctrl+P** after a reply finishes. Search for **Make reply table searchable** or **Create board from checklist**. Ferro offers each action only when the latest reply contains suitable data. Enter opens a local preview or table picker. Saving still requires review.

In a completed comparison pane, use **Ctrl+P → Make reply table searchable**. One table opens directly as **Agent table**. For several tables, filter by heading and press Enter. Only the selected agent’s table enters the preview. Your main Chat draft stays in place.

To extend an existing saved board, say **Add this checklist to Project board** after a checklist reply. The preview retains your existing tasks and their statuses. Duplicate names or more than 32 tasks in total stop the entire edit. Ctrl+Z undoes the addition as one change. Ctrl+S opens the normal revision review.

Use **Add this table to Project board as Services** to add one reply table to an existing dashboard. For multiple tables, select one by its headings. The table and any new search link are a single undoable edit. On a tabbed board the table goes in the first tab. If the destination changes while you choose, reopen the request.

### Open a file beside a dashboard

Ask **Build a dashboard with a link to Saved layouts**. The `layouts.saved` link opens the local picker without embedding layout names in the Mod. Type to filter, press Tab to inspect and Esc to return to the same row. Enter selects the layout. Ferro still asks before discarding unsaved layout or private Status work. Your unrelated Chat draft stays intact.

Ask **Build a dashboard with a link to theme Cobalt** to suggest a specific palette. In the editor try **Add a link to theme High Contrast**. The generated `navigate` value is `theme:high-contrast`. Only IDs from the host theme catalog are valid. The link opens the picker at that palette. Enter applies it and Esc cancels.

Use `ferro-tui mod theme-capabilities --json` to read the version 1 catalog of built-in theme IDs and names in picker order. The catalog comes from the compiled workspace manifest and excludes your current preference. For example, type **Preview theme high-contrast** in Chat to try one ID.

Ask **Build a dashboard with a link to Preview theme** or **Add a link to Preview theme** in a dashboard draft. The save review lists **Theme picker**. The live **Preview theme** link opens that picker. Use ↑ and ↓ to preview, Enter to apply or Esc to cancel. The dashboard cannot specify colors or apply a theme.

Try **Add a link to Project files** in the editor. Save and activate the link, filter by path, then press Enter to open the selected local `.ferro` file in a pinned Source pane. Esc returns without changing the layout. The schema 2 link `project.files` uses the existing project index. A Mod cannot supply a path, read the file contents or send them to an agent through this link. Restore the built-in Source pane first if you have disabled or replaced it.

Say **Build me a project explorer beside Chat** or choose **Project explorer** in **Show Mod commands**. The local preview combines Project files, the indexed file count, Git branch and operation, and a link to Runs. Customize the draft and press Ctrl+S to review it. Saving the Mod leaves the built-in Project pane available.

When the dashboard replaces **Project**, its file picker first focuses an existing pin for that file, preserving its search position if the contents are unchanged. Otherwise the first unpinned Source pane follows the selection. If neither is available, Ferro opens a new pin beside Project. Other pinned files stay in place.

### Link saved dashboards

Try **Build a dashboard with a link to dashboard project-explorer**. In an existing dashboard editor use **Add a link to dashboard project-explorer** or **Remove the link to dashboard project-explorer**. Use the exact registered ID. Workflow IDs also work with the word **workflow**.

A schema 2 link such as `{"kind":"navigate","value":"dashboard:project-explorer"}` opens the destination only when selected. Returning through a link focuses the already open Mod. Links never run the destination’s actions. Use **Diagnose Mod** followed by the source name to check dependencies. If a target changed, review its current link before opening it. Missing and incompatible destinations stay unavailable.

### Build a dashboard launcher

Ask **Build a dashboard launcher** in Chat. Search by dashboard name or ID and press Tab to mark each destination in the order you want. Clear the filter with Ctrl+U to find the next one. Press Enter to preview the links. With no marks, Enter uses the highlighted dashboard. Ctrl+S opens the save review. If a selected dashboard changes, reopen the picker to review the current versions.

To repair one dashboard reference, ask **Edit dashboard Operations: Replace dashboard link old-gate with project-explorer**. Use the exact old and new IDs. The editor previews one change and keeps the link in its original position. Ctrl+Z undoes the repair. Ctrl+S reviews the update. A link may refer to a Mod you plan to install later, so check **Diagnose Mod Operations** for availability.

### Repair a missing link from Mod status

Ask **Diagnose Mod Operations**. If the dashboard has unresolved links, press **r**. Choose a link, search the compatible saved Mods, and press Enter to preview one replacement. Existing links and the source itself are excluded. If the missing target becomes available again, reopen Mod status. Press Ctrl+Z to undo or Ctrl+S to review saving. A repeated destination needs a unique match before it can be repaired this way.

In F9, choose **Manage** and **Find uses** for a dashboard or render-only workflow. Confirmation for **Unregister** and Chat requests like **Disable Mod Weekly Review** lists up to three other available dashboards that reference the target, plus a count of the rest. This list covers direct references for the current provider. The availability change applies across projects.

Before changing a Mod, ask **Which dashboards use saved workflow Weekly Review?** or **What uses dashboard pulse?**. For removed targets, use the exact ID, such as **Which dashboards use workflow lost?**. Results include available dashboards with direct links or shared metrics, including inactive tabs. Each appears once. Filter by dashboard name or ID and press Enter to diagnose its dependencies. Press Esc in Mod status to refresh the results and return to your filter. If the selected dashboard is still available and unchanged, Ferro selects it again. Esc from the list returns to Chat.

Ask **Which dashboards have broken links?** or choose **Broken links** in **Show Mod commands**. The local list includes each available dashboard with missing or incompatible references once. Filter by name or ID, press Enter for Mod status, then **r** to choose a repair. Reopen the list after a catalog change.

### Compare plans for unfinished work

Try **Show active tasks on Project board** for a local list. **List completed tasks on Project board** shows Done rows. You can also request pending or open tasks. Search narrows the selected status. If no tasks match the status, edit your request in Chat.

Quote a board name that contains command words. For example, `Ask agents about completed tasks on "Notes about task planning": Summarize` stages only completed tasks. If you leave the question blank, the correction keeps the selected status.

Open **Show tasks on Desk** and press **Ctrl+T** to mark a task. A diamond identifies each marked row. Change the search and mark more tasks. The count includes marks hidden by the search. Press **Ctrl+K** for an agent question or **Ctrl+R** for a handoff. Both use only marked titles and statuses in board order. Review the question and recipients before sending. Esc from the question editor restores your marks. Press **Ctrl+T** again on a marked row to remove it.

Press **Ctrl+G** to see just the marked tasks in board order. You can search this list to find a mark to remove with **Ctrl+T**. A search inside the list leaves the marked set intact. **Ctrl+K** and **Ctrl+R** still use all marked tasks. Press **Ctrl+G** or **Esc** to restore your previous search and highlighted row. Removing the last mark also returns you there.

With no marks, press **Ctrl+K** in Project tasks to ask agents about all matching rows, including those below the visible page. Filter first to narrow the selection. With no filter, the selection covers the whole list for the requested status. Review the titles and statuses before sending, or turn off **Selected tasks**. The search text stays local. Esc from the send preview returns to your question. Esc from the question returns to the previous task list, filter and selection if the board is unchanged. A changed board requires a new review.

To narrow the handoff further, open **Show open tasks on Desk**, search the list and press **Ctrl+R**. With no marks, the preview includes all matching titles and statuses in board order, including rows below the visible page. The search text stays local. Empty results and changed boards leave the search open.

To create a reusable workflow, type **Create a handoff from open tasks on Desk**. Substitute your board name and choose open, active, pending or completed tasks. The local form captures matching task titles and statuses in board order. Field suggestions account for the current form, so a handoff with an Owner field can suggest adding a Deadline. Enter the owner, next step and risks, then select **Show handoff**. Ctrl+S opens the registration review. Saved workflows contain a snapshot, so create a new handoff when the board changes. Sharing a brief with agents is a separate action. Exporting a template or asking a provider to revise it includes the task titles and statuses in the template. Preview answers remain local.

With a saved workflow available, press **Ctrl+O** in the task list to search for a handoff design. Press **Esc** to return to the same filter, selection and marks. **Enter** previews the selected workflow with marked tasks, or all matching tasks if none are marked. **Ctrl+R** still uses the built-in design from the task list.

To use your own fields, try **Create a handoff from open tasks on Desk using workflow Release gate**. Ferro places the task snapshot above a copy of the saved workflow. Its choices, button and review question carry over. Defaults and filled answers stay behind. Quote names containing punctuation or the words “using workflow”. If either source is ambiguous or has changed, the request stays in Chat for correction.

The built-in handoff uses a bundled workflow. Its editable review question asks for missing verification checks and stop conditions. After saving and filling in the handoff, choose **Review workflow** in the command palette. Inspect the snapshot and recipients before approving. Creating or saving the handoff sends nothing.

For a handoff, try **Ask Codex and Claude Code about completed tasks on Project board: Summarize the work**. Use **active tasks** for In progress, **pending tasks** for To do, or **completed tasks** for Done. The editor lets you remove the task list before review. An empty selection stays local. Retrying an interrupted comparison rechecks the saved source before sending. If it changed, the question stays editable. Successful follow-ups do not reattach the task list.

Try **Ask Codex and Claude Code about open tasks on Project board: Which should we tackle first?** The comparison editor includes the titles and statuses of To do and In progress tasks in board order. Completed tasks and other dashboard content stay out of this context. Deselect **Open tasks** to omit the list. Review the recipients and message before sending. If the saved board changes, ask again to review the new list.

### Start a board from an agent comparison

Focus the agent whose latest completed reply contains a Markdown checklist. Press Ctrl+P and choose **Create board from checklist**. The local draft uses only that reply’s task titles and checkbox states. Other replies, Chat drafts and attachments stay separate. Review the board before saving it with Ctrl+S.

If the default save name belongs to a registered Mod, the review suggests a numbered name such as **Project board 2**. Check the new title and location, press Ctrl+E to edit them, or Esc to return to the draft. Explicit save names still require a unique name. Saving a new board never replaces an existing registration.

To extend a saved dashboard from Chat or a comparison, use **Ctrl+P → Add checklist to board**. Filter by dashboard name or ID and press Enter. Only checklist tasks enter the revision. Ctrl+Z undoes the addition, and Ctrl+S opens a save review.

## Share live metrics between dashboards

A saved dashboard can follow another dashboard’s metric choices. For example, place this component in a schema 2 view to follow a dashboard with the ID `pulse`.

```json
{"kind":"metrics","value":"dashboard:pulse"}
```

The host shows the first three distinct metric bindings in document order, including metrics in inactive tabs. It uses the standard metric names. Child text, labels, tables, buttons, links and nested references stay out of the parent. A dashboard supports up to four such references.

Change the metrics in Pulse and the next successful catalog scan updates every open parent. A draft shows the reference without resolving it. A missing, ambiguous, disabled, incompatible or self-referencing target shows **Unavailable**. A target with no direct metrics shows **No metrics**. Neither condition affects the rest of the dashboard.

Start a combined dashboard with **Build a dashboard with live metrics from dashboards Pulse and Team**. You can name up to four sources in order. Quote names containing “and”. For one source, try **Create a dashboard with live metrics from dashboard Pulse**. Ferro checks each source locally before opening a single draft. A missing, repeated or incompatible source leaves the request editable. Save review shows the current mapping, such as **pulse → Last test**. It uses host names and omits custom labels and live values. Editing the source later can change that mapping. The draft stores references. The saved dashboard shows current readings.

To make this connection in Chat, say **Edit dashboard Summary: Add live metrics from dashboard Pulse**. Use the registered name or ID of a dashboard with direct metrics. On tabbed dashboards the first tab is the default. Say **Add live metrics from dashboard Pulse to tab Checks** or **Add live metrics from dashboard Pulse to this tab** to place them elsewhere. The preview selects the affected tab. A dashboard can include each source once. The local preview shows the source ID. Ctrl+S opens the revision review.

In the editor, **Remove live metrics from dashboard pulse** works by exact ID even if Pulse is gone. If the reference is the only item in its group, add another item first. Undo with Ctrl+Z.

**Which dashboards have broken links?** also checks metric sources. Open an affected dashboard’s status and look under **Shared metrics**. Press **r**, choose the metric source, then select an available dashboard with direct metrics. Enter previews the replacement. Ctrl+Z restores the old reference. Navigation links to the same ID stay unchanged.
