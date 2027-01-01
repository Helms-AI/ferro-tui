# Designing a Mod with an assistant

## Build and revise in Chat

Try “Create a dashboard showing test and build status” or “Build me a Mod that shows test results in a dashboard”. Both open request review. “Create a Git dashboard beside Chat” starts from a local template and works offline. Use PgDn and PgUp to review long requests and manifests. Pages keep one line in common, including after resizing.

With an assistant selected, type `/mod build` or try `Build a Mod for release notes with a title and a Ready toggle`. Review the full request before each send. Press Enter to send or Esc to edit. Esc during generation cancels the request and keeps the last valid draft.

The request lists the host’s supported field kinds and limits. Inspect the same contract with `ferro-tui mod form-capabilities`. Generated forms may describe fields and choices. The host supplies the render action and rejects provider-supplied defaults. Compatible defaults from a saved form remain local. A response over 16 KiB needs a smaller design.

Use Tab to move between the conversation and the interactive preview. Narrow terminals show one at a time. Try the fields, then switch back and ask `Add a notes field and include it below the title`. Each valid response replaces the preview. Type `Undo` or `Redo`, or use Ctrl+Z and Ctrl+Y, to navigate revisions locally.

Follow-up requests include the current form definition and your new instruction. Preview values, field defaults, earlier messages and save locations stay local. Anything you type into an instruction is shared when you send it. The preview renders Markdown locally and cannot launch a command.

Type `Keep it under Quality` to choose a menu or use Ctrl+S for the Mods menu. Review the path and manifest. Ctrl+E edits the save settings, Esc returns to the draft from review, and Enter confirms creation and opens the Mod. Unsaved drafts last only for this builder session.

## Start from a template

Type `Create a mod called Release Notes. Put it in a new Quality menu` in Chat. Ferro opens the six-step wizard and fills in **Release Notes** and **Quality**. The three local templates work offline. Opening the wizard sends nothing to a provider.

## Build a workflow offline

Ask **Build a workflow called Release check with fields Branch, Owner and Risks**. Ferro opens a local preview with the fields in that order. Use 1–12 distinct text labels. Spaces, hyphens and underscores map to the same field ID separator. For example, use either **Build ID** or **Build-ID**.

Press Tab to edit and ask **Add a toggle called Reviewed**. Ctrl+Z undoes that edit. Ctrl+S takes you to the save wizard with the name filled in. The saved form renders a brief locally. It cannot run commands or submit a request.

For a subset, ask **Add field Status from workflow Status report** or **Add fields Notes and Status from workflow Status report**. Separate labels with commas or **and**. The new fields follow the order in your request. Each label must identify one field.

Use **Add fields from workflow Status report** in the builder to append the fields from a saved render-only workflow. The copy keeps field IDs, types, order and choices. Its output uses labeled lines. Original answers, defaults, commands and template text stay behind. If any ID or label conflicts or the result exceeds 12 fields, the entire edit is rejected. Ctrl+Z removes the whole addition.

In the builder, try **Rename field Owner to Reviewer**. You can also select Owner in the preview, press Tab and ask **Rename this field to Reviewer**. The field ID and entered answer stay the same. Matching generated output labels change too. Custom prose stays untouched.
Ask **Change choices for Status to Queued, Active, Ready**. For the selected field, try **Change choices for this field to Queued, Active, Ready**. Provide at least two distinct options. If the current selection disappears, the preview selects the first new option. Ctrl+Z restores the old choices and the displaced answer.

Use **Remove field Owner** or select the field in the preview, press Tab and type **Remove this field**. Ferro removes the field and its generated output line together. It preserves at least one field and refuses to rewrite custom prose. Ctrl+Z restores the field and its preview answer while the edit is in history. Ctrl+Y repeats the removal.

Use **Move field Owner first** or **Move this field up** to rearrange inputs. You can also move a field down or last. For a generated brief, the output follows the new order. Ferro leaves custom templates untouched. Renaming a generated workflow also renames its output heading, including on copies.
For a dedicated pane, ask **Build a workflow called Release check with fields Branch and Owner in Status**. Review the form and save with Ctrl+S and Enter. In **Bind Status**, press Enter to apply the selected form or Esc to keep your current pane. The saved workflow stays available either way.
After saving, try **Edit workflow Release check: Rename field Owner to Reviewer** in Chat. Ferro checks the current file and opens an editable revision. An instruction it cannot apply locally stays in the editor. Ctrl+S shows a diff before you decide whether to save. You can also use the exact Mod ID.
In the saved form, use ↑ and ↓ to switch fields. Tab switches panes. **Enter Preview** renders the selected action locally. **Enter Run** identifies an executable action on a Mod that provides one. If a reload replaces the selected action, choose an action again before pressing Enter.
## Ask for a custom form

1. Confirm the name. At **Template**, choose **Design with** followed by the active assistant’s name. This option appears when Ferro has a provider selected and available.
2. Edit the description. Ctrl+U clears the field. Try `Collect a release title, a Ready or Blocked status, and notes. Format a short Markdown update.`
3. Press Enter to preview the full request, including Ferro’s instructions and the description. Use Page Down to read it. Esc returns to editing. **Enter sends the preview** to the named provider.
4. Esc cancels generation and keeps your description. If the provider fails or returns an invalid form, revise the text and preview it again. Esc from the description returns to the template list.
5. After a valid response, choose the folder, menu and position. Ferro remembers the folder after you create the Mod.
6. Review the destination and the proposed `mod.json`. Use Page Down to inspect the entire manifest. Press Enter to create and register the Mod, or Esc to go back. Ctrl+E opens the installed manifest in the editor. Ctrl+S validates, saves and reloads it.

## What is shared

Ferro launches a separate provider request in a temporary empty directory. The prompt includes the fixed form schema and the editable description. Ferro omits conversation history, attachments, project contents and wizard settings. Anything you leave in the description is shared, including text copied from your initial message.

The provider may supply a title, one to twelve validated fields, a Markdown template and a button label. Fields support text, toggles and selection lists. Ferro generates a single `render` command. The provider cannot choose an executable, permissions, a destination path or menu placement. The resulting Mod works with every provider through the same local rendering path.

## Build a dashboard

For navigation, give the assistant an exact reference such as `workflow:release-gate` or `dashboard:pulse`. It receives the supported reference formats without a list of installed Mods. A follow-up includes any references in the current design. Review shows how many distinct Mod IDs the design contains, including references from inactive tabs. When IDs cannot fit beside the count, review lists them above the full request. The summary identifies static text, lists and table data present in this design. Check the request before sending.

In Chat, try `Build me a project dashboard with build status, the latest test result and a button to run tests. Put it under Development.` In an open builder, start with `A project dashboard`. Review the prompt and press Enter to send it. A final sentence such as `Put it under Development.` sets a local menu preference. You can change that preference when saving.

Ferro previews complete, validated dashboard components as the assistant sends them. Some assistants return everything at once. Only a valid final response becomes a revision. Esc cancels an unfinished response. Undo and redo operate on completed revisions. Tab focuses the preview, left and right switch tabs, and Page Up and Page Down scroll. Preview buttons cannot run anything.

Try `Put the metrics side by side. Add a second tab with a release checklist.` Follow-ups include labels and static content from the layout. Ferro resolves the metrics locally and leaves the observed values out of the prompt. Lists and tables contain static design content. Live metrics show the workspace file count, available tools and latest check, test or build outcomes. An old observation is marked stale. Missing results stay empty until a run finishes.

Press Ctrl+S to review the destination and the generated version 2 manifest, then Enter to save and open the dashboard. The installed buttons use the existing check, test and build commands and their host approval policies. Editing the layout cannot add programs or command arguments. Existing version 1 forms keep their original behavior.
