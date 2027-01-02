# Create a Mod in Chat

Ask `Show Mod commands` or `What can I do with Mods?` in Chat. Type to filter, then press **Enter** to put an example in the composer. Edit it or press **Enter** again to submit. The local guide includes a workflow shortcut when this chat has a reusable prompt. The shortcuts `/mod help` and `/mod workflows` open the guide and saved workflows unless a Mod already owns that name.

In **F2 Chat**, type `Create a mod called Project Checks. Put it in a new Quality menu.` This opens a local wizard. You can also start with `/mod new`, **F9 → Create Mod** or **Ctrl+P → Create Mod**.

1. Confirm the name or change it. Ferro uses it to suggest a stable folder name and ID.
2. Choose **Project checks**. **Greeting** and **Formatted report** also work offline. With an assistant selected, [Design with an assistant](MOD-DESIGN.md) lets you preview a request for a custom form.
3. Enter the **Mods folder**. Use **Ctrl+U** to replace the suggestion. Paths can be absolute, relative to your project or start with `~/`. Ferro remembers the parent folder after a successful creation, including across restarts. Each new Mod gets a separate subfolder.
4. Use the arrow keys to pick an existing destination or type a new name. Built-in destinations are **Mods**, **Tools**, **Settings**, **Commands**, **Agents**, **Layout** and **Choose pane**. A new menu appears under F9 and in Ctrl+P. Up to three custom menus also get F10–F12 shortcuts, shown when space permits.
5. Place the item at the end, before or after a label. Enter the exact label for a relative position. If the label is missing, Ferro appends the item.
6. Review the destination, actions and fields or dashboard components. Use **↑↓** to scroll. Press **Tab** to inspect the full JSON manifest and **Tab** again to return to the summary. Press **Enter** to create and register, **Esc** to go back or **Ctrl+C** to leave. Ferro refuses to replace a pre-existing manifest.

The save summary groups the destination by folder and keeps the Mod ID beside `mod.json` when space allows. Press **Tab** for the full manifest and **Tab** again for the summary.

## Check a Mod in Chat

Ask **Diagnose Mod Release gate** or **Is Mod Release gate working?** to see the latest scan for the selected provider. The status distinguishes a disabled registration, a broken Mod, a missing route and a binding that needs repair. Chat access is a separate permission. This check runs no commands and sends no request. Press Enter to manage the matching registration.

## Enable or disable a Mod

Ask **Disable Mod Release gate** or **Enable Mod release-gate**. Check the selected registration and path before approving. This affects all projects using the same Mod catalog. Disabling leaves the files on disk and removes Chat access. Enabling makes the Mod available again without giving a provider access. Use F9 → Manage → Enable in Chat for that separate review.

## Recover a paused provider binding

Select the affected provider in Chat and ask **Repair Mod Greeting**. Use the Mod ID for names containing punctuation or conjunctions. Ferro checks that provider locally. Review the provider, Mod and replacement path before approving. A modified binding loses its local edits on approval. Cancel to keep the file and draft. If the provider or file changes during review, request a fresh check.

A repair does not enable Chat access or edit the source manifest. For a broken manifest, use **F9 → Manage → View details**.

## Replace a pane with a dashboard

Ask **Which panes can I customize?** or **Show pane bindings** in Chat. Move through the list to see the supported Mod types and how many match your current provider. Press Enter to review a replacement or Esc to return to your draft. **Unavailable** means a saved selection no longer resolves to a compatible Mod.

Run `ferro-tui mod pane-capabilities` to list the available panes offline. Append `--json` for contract version 1. Each entry in `slots` has a stable `id`, the `label` used in Chat and Settings, and a `dashboard_schema`. Only Status advertises `form_schema`. Schema support describes a presentation option. It grants no permissions.

If two registered Mods share an ID or file path, a previously selected dashboard becomes unavailable. Resolve the conflict or choose **Built-in**. A valid update at the original path can reload without selecting the dashboard again.

Ask “Use dashboard Pulse in Tools” with the installed Mod name or ID. Ferro highlights the selection locally. Press Enter to apply it across layouts, or Esc to keep your draft. “Show Tools pane choices” and “Restore built-in Tools” both open the picker with the original pane highlighted. Use the pane label from Settings. If you replace Chat itself, you can always return through Settings.

For a new design, ask “Replace the current project explorer with something better”. Customize the local preview, then use Ctrl+S to review the save. After saving, **Bind Project** highlights the new dashboard. Press Enter to use it across layouts, or Esc to keep the saved Mod without changing Project.

After saving a Project explorer, say “Replace the current project explorer with dashboard Project explorer”. Check the highlighted dashboard in **Bind Project** before pressing Enter. To switch back, say “Restore the built-in project explorer” and confirm **Built-in**. The same replacement wording works with other pane labels, for example “Replace the Tools pane with dashboard Pulse”. Changes apply across layouts.

Open **F5 → Pane bindings**, choose a pane and select an installed dashboard. This changes its presentation across layouts. Choose **Built-in** to restore the original view. Only Status also accepts render-only forms.

The list stays in place while Mods reload. If your selection changes on disk, becomes ambiguous or no longer matches the provider, Ferro leaves settings alone. A row marked **Changed · Reopen** stays unavailable until you reopen the picker. You can still select Built-in or another dashboard.

## Use the pane

To [invoke a command from Chat](CHAT-MODS.md), enable that Mod in **F9**. You can still use its pane with Chat disabled.

Ferro opens a temporary split. Drag its title to dock it elsewhere. **Ctrl+P → Save layout as** saves the pane reference. Typed values and results stay in memory. **Ctrl+O** replaces the focused pane instead. Reopen a Mod by name or ID with `/mod project-checks`.

- **↑ ↓** selects a field or an action. **← →** changes a choice. **Space** flips a toggle. **Enter** runs the selected action. From a field, the first command is the initial choice. Selecting a different action changes that choice. Reordering keeps the same action. If it disappears or changes behavior, select an action again.
- Try typing part of an error message in **Filter diagnostics**, then press Enter. Select a matching diagnostic in Output and use [Ctrl+K to compare suggestions](VERIFICATION.md). The Mod filters the result, while **F7** keeps the complete report. **Failures only** suppresses successful results in the Mod.
- From the Mod itself, use **Ctrl+G** to stage the result in Chat or **Ctrl+K** to preview sharing it with selected agents. Changing the provider in **F5 → Agent** keeps the form. Each provider gets a [Ferro-managed binding](MODS-FORMAT.md#what-each-provider-loads).
- Ask “Which Mods are paused?” to search for broken registrations or paused provider bindings. Enter opens Manage Mod. For a manifest that never loaded, search by its directory name. Disabled Mods stay in F9. Reopen the list after a rescan if the selected Mod changed.
- If a watched Mod stops loading after a JSON edit, ask “Fix Mod Pulse” using its last known name or ID. Ferro opens the scanned source locally at the decoder error when possible. Edit and save to apply a correction. For a file that never loaded successfully, use F9. “Repair Mod Pulse” handles provider bindings separately.
- To start from the last working JSON instead, ask “Recover Mod Pulse”. Review the unsaved recovery draft, then press **Ctrl+S** to save or **Esc** to discard. This requires a previous valid version of the same Mod in this session. Recovery does not grant Chat access or run commands.
- **Ctrl+E** opens the local manifest. Change a label or template and press **Ctrl+S**. A conflicting edit, duplicate Mod ID or validation error keeps the draft open. If the JSON decoder locates the problem, press **Ctrl+G** to jump to it. The hint stays visible while you navigate and clears when you edit. Press **Ctrl+S** to check again. Ferro reopens a saved file only when its path and revision match. **Ctrl+U** clears the document for pasting a replacement. **Esc** offers to discard unsaved edits.

## Load and recover

Choose **F9 → Load from folder** for one Mod or **Add directory** for a collection. Ferro scans registered locations and supported CLI companions about once a second. It detects file replacements as well as in-place saves. Compatible inputs keep their values and selection. Rendering can refresh automatically. Commands that run tools always require an explicit invocation.

A new CLI with a [recognized companion manifest](MODS-FORMAT.md) triggers a processing dialog when the workspace is idle. Ferro checks the executable and creates missing provider bindings. While you type, discovery can finish in the background. Open **F9 → Mod activity** to see results, **d** for files and routes or **r** to rescan. During processing, **Esc** continues in the background. **Ctrl+C** pauses scanning until a rescan.

Ask **Grant Chat access to Mod Release gate** to review the exact commands, fields and choices before granting access. Press **y** to allow sharing this version’s descriptions across projects with Chat providers you use. Every invocation still requires separate approval. **Revoke Chat access for Mod Release gate** stops future sharing after confirmation and leaves the local pane enabled. **n** cancels either request.

Ask **Show history for workflow Release gate** to choose among up to three earlier designs in this session. F9 → Manage shows **Design history** when several earlier designs are available. Older versions can expire as the catalog reaches 64 previous designs across workflows and dashboards. History excludes answers and field defaults. Previewing an earlier design keeps compatible defaults from the current registration.

Ask **Compare workflow Release gate** or choose **Compare previous** in F9 → Manage for a form. For dashboards, choose **Design history** and select a version. The builder opens the preceding design from this session. Press Ctrl+Z for **Current**, Ctrl+Y for **Previous** and Tab to switch between the summary and the preview. Ctrl+S reviews changes before saving. The comparison keeps the registration and compatible defaults.

**Restore previous version** replaces the whole file with its previous valid version from this session and turns off Chat access. If the file or its previous version changes during confirmation, reopen Manage and review again.

Choose **F9 → Manage** followed by the Mod name to move its menu item, edit, disable, restore a previous valid revision in this session or unregister. Use the editor for precise placement. Package-managed CLI companions are read only. Unregistering leaves files in place. A malformed revision keeps the last valid pane visible when possible and pauses its actions until repair.

See the [manifest reference](MODS-FORMAT.md) for a working example, supported actions and executable approval rules.

## Monitor active requests

Ask **What are my agents doing?** or **Which agents are running?** in Chat for an instant view of active requests. It works offline and during a reply. Each row shows the conversation type, provider, current phase and elapsed time. Press Esc to return. The status question stays local and uses no additional model request.

Ask “Build a Mod that monitors my running agents”. The offline preview starts idle. Save it beside Chat, then start a conversation or comparison. The `agents.running` metric counts active and stopping requests in this workspace. Two simultaneous requests to the same provider count separately. External CLIs, queued prompts and build jobs are excluded. Prompts, outputs and provider names stay out of the metric.

The **Agent activity** row shows how many requests are reading, searching, using tools, responding or stopping. Requests without a more specific phase appear as working. To update a saved monitor, open it for editing and say **Add agent activity**.

Select **Open Agents** on a saved monitor to see the same choices as F8. Busy side agents show their current phase. Select one to focus its pane. Opening the menu sends no request.

## Find a starter

Use `ferro-tui mod starter-guide --json` for the version 1 catalog of built-in dashboards and workflows. Each entry includes its ID, title, kind, schema version and editable Chat prompt. Pass an exact ID to inspect one unregistered preview, for example `ferro-tui mod starter-guide git-dashboard --json`. Omit `--json` to read the list or an indented manifest in the terminal. This command reads only bundled designs and does not register or run them.

Ask **Show starter templates** in Chat. Search by title, kind or ID. For example, type **mission-planning**. Press **Tab** to preview the built-in design or **Enter** to place an editable creation request in Chat. Edit the name and press Enter to open the draft. **Esc** leaves the original request intact.

## Offer a review question

Ask **Show history for workflow Daily** to compare earlier questions in the current session. The preview separates the question from the rendered brief. **Ctrl+Z** shows the current version, **Ctrl+Y** returns to the earlier one and **Ctrl+S** opens the save review.

Try **Build me a pull request review workflow** to look for regression risks and missing tests, or **Create a mission planning workflow** to check dependencies, verification and stop conditions. Both bundled forms include a suggested question. Review it before saving and edit it before sending.

In a workflow preview, focus **Ask** and type **Set the review question to Which blockers remain?** Repeat with new wording to replace it, or use **Remove the review question**. These edits work offline. **Ctrl+Z** undoes an edit and **Ctrl+S** opens save review. The question stays local during provider design revisions. Portable form designs omit it.

A schema 1 form with one render command can include an optional `"review_question": "Which blockers could prevent release and how can we verify them?"` at the top level. Use a single line up to 240 UTF-8 bytes without braces, file mentions or surrounding whitespace. The question is static. It cannot choose a provider, insert fields or run a tool.

Ask **Show my saved workflows**, search by name or ID and press **Tab**. Details show the render command, fields and optional agent question without current answers, defaults or the template body. Press **Esc** to return to the same search or **Enter** to open the workflow.

Uncheck the workflow in **Ask agents** to send just the edited question. Ferro still verifies the saved workflow before preview, approval and retry. If the workflow changed, reopen the question.

For a one-off review, fill in an unsaved workflow with an agent question and press **Ctrl+K** in the builder. Edit the question, recipients and optional brief. **Enter** previews the request before approval. Blank-field hints stay local. **Tab** switches between replies and **Ctrl+C** stops the selected review. Once all reviews finish, **Esc** returns to the same answers. The reviews use the selected agent conversations without registering the draft or changing your pane layout.

If a dashboard links to this workflow, select that link and choose **Ctrl+P → Review linked workflow**. The action uses the latest matching result from the standalone workflow pane. It leaves dashboard content and separate bound form answers out of the request. **Enter** on the link still opens the form.

After rendering, ask **Review workflow Daily** in Chat to select available agents or **Review workflow Daily with Codex and Claude Code** to require both. The question opens for editing. If a name contains “with”, use the workflow ID. Missing questions and stale briefs stay local.

Render the saved workflow in its own pane. With agent comparisons available, choose **Ctrl+P → Review workflow question**. Edit the question, select agents and inspect the rendered brief separately. **Enter** opens the send approval. **Esc** cancels. After changing the form, render it again before reviewing. The regular mission action remains available.

## Combine workflow templates

When two steps should use the same answer, ask **Add saved workflow Desk as a step reusing matching fields**. A match requires identical field ID, label, kind and choice order. Existing answers remain in place and incoming defaults stay out. Field edits also detect labels that differ only by Unicode canonical spelling or a zero-width space. To resolve a collision, give the fields distinct visible names. The ordinary add command still rejects duplicate fields.

In a workflow preview, type **Add a workflow step** in Ask. Filter built-in and saved designs by title or ID. **Enter** appends the selected step and **Esc** returns to your unchanged instruction. If a field conflicts, press **Tab** to check for a match. When details label each field **Reuse** or **Add**, press **Ctrl+R** to accept sharing. **Enter** never shares answers.

Press **Tab** on a step to review its fields and compatibility. **Esc** returns to the same search and row. If the step fits, **Enter** checks it again and adds it. The details view excludes saved defaults, answers and template text.

In the builder, focus **Ask** with **Tab** and try **Add saved workflow Status report as a step** or **Add workflow template pull-request-review as a step**. Ferro appends the fields and instructions without importing defaults. Your existing answers and render button stay in place. **Ctrl+Z** removes the entire addition and **Ctrl+Y** restores it. A step contributes text to the rendered brief. It cannot launch commands.

Ask **Create a workflow called Release using saved workflows Brief and Status report**. Supply two to four enabled render-only workflows in order, using exact IDs or unique registered names. Quote names containing “and”. Each source must still match its registration. There is no fallback to a built-in with the same name. The preview copies the instructions and field definitions. Later source edits do not change the copy.

Ask **Create a workflow called Release from a template** to mix built-in and saved workflows. Press **Tab** to mark up to four, **Ctrl+U** to clear the search and **Ctrl+R** to review. Reorder with **←→**, remove with **Tab** and preview with **Enter**. A conflicting or changed workflow is selected for correction. Source instructions travel with the design. Saved defaults, live answers and grants stay behind. Review the text before saving or sharing it.

Ask **Create a workflow called Release using templates Mission planning and Pull request review**. Use two to four distinct built-in titles or IDs. Separate longer lists with commas. Ferro combines the original instructions and fields in order. **Show workflow** renders a single brief locally. It does not run an agent or send a review.

Press **Ctrl+Z** to return to the first workflow under the new name, **Ctrl+Y** to restore the combination, and **Ctrl+S** to review registration. A conflict leaves your original prompt in Chat.

## Reuse an instruction from Chat

Ask **Turn this conversation into a reusable workflow**. Press Enter on a completed prompt to preview it alone. To combine instructions, mark prompts with Space or click their checkboxes. Enter previews just the marked prompts, numbered in conversation order. Repeated prompts appear once at their latest position. Replies, attachments and other turns stay out. Press Esc in the picker to cancel.

Press **Right** to read the highlighted prompt in full before keeping it. Scroll with the arrow keys or Page Up and Page Down. Home and End jump to the first and last passages. Space changes the mark. Esc or Left returns to the same row. Enter only previews from the list.

The preview adds **Target** and **Notes** fields. Check the prompt for private details before saving. Ctrl+S opens the save review. Asking a provider to revise the draft includes its template text and requires a separate send review. Prompts with existing field placeholders or content above the form limits cannot be reused directly.

In a draft preview, a blank text answer appears by label inside the rendered instructions, for example **Review ‹PR or branch›**. Type into the form to see the actual sentence. These cues stay out of saved defaults and real output. Ferro omits them if the expanded preview would exceed 128 KiB.

In the builder, press Tab from the preview to **Ask** and type **Name this workflow Release gate**. You can also say **Rename this form to Release gate** or **Rename this dashboard to Quality metrics**. The local title edit supports undo and redo. For new Mods the title becomes the suggested registration name. Editing an existing Mod changes its title only, keeping its registered name and ID. Ctrl+S still opens review.

To reuse a prompt with different inputs, try **Replace "feature/orders" with a field called Branch**. Quote the exact text as it appears once in the template. The preview substitutes a new, empty text field in place. Type an example value to test the result. Undo restores the original text. Check the entire save review for other private details.

Ask **Show my saved workflows** or choose **Saved workflows** from F9. Type part of a name or ID and press Enter to open the selected form. The list includes enabled render-only forms available to the current provider. If a file changes during selection, reopen the library. The picker keeps your Chat draft and attachments.

To return later, ask **Open workflow Reusable workflow** or **Open my saved form Release gate**. If names overlap, use the exact Mod ID. Ferro checks the source, then opens or focuses the pane without running it. Existing answers remain in place.

## Build a workflow dashboard

Ask **Build a workflow dashboard**. Filter by name or ID and press **Tab** to mark workflows in the order you want them. Clear the filter with **Ctrl+U**. Press **Enter** to preview the marked set or just the highlighted form if nothing is marked. **Esc** returns to your request.

The dashboard contains links to up to 64 saved workflows. Answers, grants and prompt text stay out of the dashboard. Review the preview with **Ctrl+S**. A link opens the form without submitting it.

## Export a workflow

Ask **Export workflow Release gate to team.json**. Use the registered ID if the name is ambiguous. Edit the path and press Enter to review the destination, then confirm to create a new file. Existing files are never replaced.

The template includes the title, instructions, field definitions, choice labels and button label. Review those for private details. Form answers, saved defaults, menu placement, identity and permissions stay local. To try the file in a separate draft, ask **Import workflow template from team.json**.

## Check a workflow before import

Run these commands offline. Omit `--json` for plain text.

```sh
ferro-tui mod workflow-capabilities --json
ferro-tui mod check-workflow team.json --json
```

The first command reports the file version, form schema, byte limit and render action. The second uses the same loader as Chat. It reports validity and field count. Invalid files return a nonzero exit code and a short issue. Neither command registers a Mod or prints template content.

## Import a workflow

Ask **Import workflow template from team.json** or just **Import workflow template**. Check the path and press Enter to read the file. Relative paths start at the project folder. Esc cancels and keeps the request. Errors leave the path editable.

Try the [example workflow](examples/workflow.json) with **Import workflow template from docs/examples/workflow.json** in this repository. Enter a branch to test the report, press Tab to customize the draft and use Ctrl+S to review a separate save. Editing the preview leaves the source file alone.

The file contains one template with `pack_version` 1 and `form_schema` 1. The limit is 16 KiB. Use a title, fields, template text and one button label. Ferro supplies the render action and preview identity. Exclude saved defaults, registration metadata and executable actions. Check the text before sharing or asking a provider to edit it.

## Prepare a pull request review

Ask **Build a Mod that helps me review pull requests** or **Create a PR review form called Release gate**. You can also select **Pull request review** under `/mod forms`. Press Ctrl+S to review the design before saving it.

In the saved form, enter a pull request or branch, choose a review focus and add notes. Press Enter to render the brief locally. The form reads no repository data and posts no comments. Use Ctrl+G to attach the result to Chat or Ctrl+K to review sharing it with selected agents. Include the diff or provide a target the selected agent can access.

## Find form Mods

Ask “What can form Mods do?” or enter `/mod forms`. Search for a starter, the Status picker or a saved form by name. Enter puts an example in Chat for editing. Submit it to open a local preview or picker. An installed Mod named `forms` keeps its slash command.

Run `ferro-tui mod form-capabilities --json` for the supported field types and limits of render-only previews. Omit `--json` for the readable version. The command uses the host schema without reading personal forms.

## Use a form in the Status pane

Try **Replace the Status pane with a status report form**. You can also say **Build a greeting form in Status** or **Create a pull request review workflow in Status**. Review the local preview and press Ctrl+S. After you save, Ferro highlights the new form in **Bind Status**. Press Enter to use it across layouts. Esc keeps the form installed and the current Status pane unchanged.

Ask “Build me a status report form” or “Create a greeting form” to try a working form offline. To pick a name up front, ask “Create a status report form called Daily Brief”. The wizard and Chat share the bundled [Status report](../hosts/terminal/internal/mod/status_report.json) design. Type into the preview and press Ctrl+S to review the save. Esc returns to your draft. Saving registers the form locally without saving your sample answers or changing your Status binding. If the suggested name is already registered, save review offers the next free name, such as “Status report 2”. The original stays intact.

To customize a form before saving, press Tab to focus Ask and type “Add a text field called Owner”. The preview adds a field and a matching line in the report. Earlier answers stay in the preview. Use Ctrl+Z to undo or Ctrl+Y to redo the change. Each form supports up to 12 fields.

Try “Add a toggle called Reviewed” or “Add a choice field called Priority with Low, Medium, High”. Tab back to the preview, move to the field with ↑ or ↓, then use ← or → to change its value. A new toggle starts off and a choice starts at the first option. Trying a value leaves those defaults unchanged.

To use an installed form as a template, ask “Copy form Status report as Weekly”. Try or change the new form in the preview and press Ctrl+S to review a separate save. The copy keeps field definitions, choice options and report text. It starts without saved defaults, temporary answers, menu placement or Chat permissions. Review the report text for anything specific to your project before sharing.

To reopen a local form offline, ask “Edit my saved form Status report”. Add a field, then press Ctrl+S to review the changes before applying them. The editor starts with the saved defaults. Temporary answers in the live pane stay private. F9 offers the previous version after a save.

To compare a form with its previous design from this session, ask “Preview previous form Status report” or “Restore form Status report”. Both open a draft. Ctrl+Z shows the current design and Ctrl+Y returns to the earlier one. Ctrl+S opens the diff. Review removed fields before confirming, since their temporary answers will be cleared. Compatible defaults come from the current form.

After saving, ask “Use form Status report in Status” or open **F5 → Pane bindings → Status**. Choose the form by name. Type into its fields and press Enter for a local preview. Use the arrow keys to move between fields or change a selection. To restore the normal workspace summary, choose **Built-in**. In Pane bindings, press Tab to focus an installed replacement that is already in your layout. Enter changes the binding.

Ask “Edit my Status form” or pick **Edit bound form** in `/mod forms`. The editor opens the registered design even when several forms are installed. It leaves temporary answers in the pane. Try “Add a text field called Owner” and use Ctrl+S to review before saving. After a form reloads, use ↑↓ to select its action again before previewing. Esc leaves an unchanged saved form directly. If you changed a sample answer or started an edit, Ferro asks before discarding it.

In Chat, ask “Show Status pane choices”, “Use form Team greeting in Status” or “Restore built-in Status”. Use a form's ID if names overlap. Check the highlighted row and press Enter to apply it across layouts, or Esc to cancel. Changing bindings clears temporary form input.

Settings and **Show Status pane choices** highlight the current choice when available. **Restore built-in Status** highlights Built-in instead. Applying a choice returns to the Status row. Esc from Settings returns to that row without applying changes. Esc from a Chat request returns to Chat.

When you return from an agent comparison with Ctrl+X or undo a generated layout, unchanged Status forms recover their temporary answers and selection. Preview results and edit history stay behind. Changing providers, replacing the form or interrupting its registration clears the saved answers.

The binding is saved locally. Each pane keeps its own temporary input and result. Only enabled forms with a single render action are eligible. A form that runs a command cannot replace Status. If the form changes while you work, check the fields and select again before previewing.

### Measuring workflow picker redraws

From `hosts/terminal`, run `go test -run '^$' -bench '^BenchmarkWorkflowPickerFrame' -benchmem -benchtime=100x ./internal/studio`. The benchmark alternates between the first and last of 15 completed prompts of 8 KiB each. It measures menu rendering on a simulated terminal, excluding conversation setup and terminal I/O.

### Measuring saved library search

From `hosts/terminal`, run `go test -run '^$' -bench '^BenchmarkLibrarySearch$' -benchmem -benchtime=100x ./internal/studio`. Each case starts with 1,000 synthetic dashboard or workflow references. The benchmark measures option lookup and footer matching after opening the picker. It excludes painting and filesystem access. The picker retains search keys for the open snapshot and one result list. Choosing an item still rechecks the source.

### Measuring dashboard link scans

Run `go test -run '^$' -bench '^BenchmarkDashboardLinkScan$' -benchtime=100x ./internal/studio` in `hosts/terminal`. The test uses 1,000 local dashboards, each with four links to other dashboards and one host menu link. Every tenth dashboard has an additional missing reference. Checks stop at the first unresolved reference per dashboard. Each scan resolves a given destination once and discards those results before the next request.

## Open a Mod with a shortcut

Ask **Show Mod shortcuts** in Chat. Search by name, ID or key. Press Enter to choose a free key or clear the existing assignment. Esc returns to the search. Selecting an option drafts a request by Mod ID. Press Enter in Chat to review the change.

Ask **Set shortcut Alt+3 for dashboard Desk** or **Clear shortcut for workflow Daily**. Review the old and new keys and destination before approving. Ferro updates the registered file across projects and turns off its Chat permission. Your conversation stays open. If scanning is paused, use **F9 → Rescan**.

Add `"open_key": "3"` at the top level of a dashboard or a render-only form with fields. Choose one digit from 1 through 9. After the next scan, press **F9** and then **Alt+3** to open the pane without running its commands. Plain digits search the menu. The shortcut is local to the Mods menu. It does not grant Chat access or change action approvals.

Search **F9** for `Alt+3` to find a conflict. If two enabled Mods request the same digit, change or remove one assignment before using it. An unavailable or changed registration needs a fresh scan or a compatible agent. Older hosts that do not recognize `open_key` require removing the property.

## Discover menu contributions

Ask **Show Mod contributions** in Chat to explore built-in destinations and shortcuts. Choose a row to draft a local lookup. **Show Mods in Tools** lists enabled entries assigned to Tools. Substitute an exact custom menu label, such as **Show Mods in Design & QA**. Enter opens management for the selected registration.

For offline tooling, `ferro-tui mod contributions --json` reports version 1 menu and shortcut capabilities. It describes the host without reading any local registrations or paths. The wizard and shortcut guide use the same menu names and digits.

Use **Move dashboard Desk to the Tools menu** or **Move workflow Daily to the Engineering menu** to change a registration. A custom menu appears after the first active contribution. Review the destination and path before approving. This clears the previous relative position and Chat permission, preserves the launch shortcut and leaves the current pane focused. Verify with **Show Mods in Tools** or **Show Mods in Engineering**.
