# Working in Ferro TUI

**Chat** combines an assistant and a summary of the open folder. **Project** docks a file list beside the source and conversation. **Tools** puts the action list beside project status and command output. The views share the same file selection, conversation and most recent result.

## Preview a theme

The terminal reads `~/.config/ferro/ui/theme/appearance.json` on startup, once a second and on **Ctrl+L**. Set `FERRO_THEME_HOME` to use a different directory. Installed themes live under `themes/` in that directory. For example, select `ferro.midnight` to use `themes/ferro.midnight.ferro-theme.json`. Replacing a package refreshes the colors even when the theme ID and preference revision stay the same. The terminal makes no catalog requests.

Type **Show themes** or **Preview theme Cobalt** in Chat. You can also choose **Ctrl+P → Preview theme** while keeping another draft. Use ↑ and ↓ to compare palettes and their sample status colors. Enter saves a terminal override. Esc returns to the active theme, including any changes received during the preview.

A saved terminal choice takes priority, including Ferro saved by earlier versions. Choose **Use shared theme** in the preview or cycle **F5 → Theme** past High Contrast to **Shared**. Both controls leave the shared file untouched. If you remove a local override’s package, the terminal keeps its ID and follows the shared choice until you reinstall it.

The shared engine chooses variants and supplies a built-in fallback when a package lacks the requested mode. The terminal passes appearance, contrast and reduced-motion preferences from macOS or GNOME to the engine. Headless sessions default to dark. Explicit built-in selections keep their own light or dark mode. System high contrast still takes priority. Set `NO_COLOR=1` for monochrome output.

## Layouts

Drag a pane title to the edge of another pane to dock it there. Drop in the center to exchange positions. The destination indicates the result before release. Press Esc to cancel. In Ctrl+P, choose a docking direction or **Swap with a pane**, cycle targets with Tab and press Enter. If the panes cannot fit, enlarge the terminal or pick another target.

Focus a pane with Tab or a mouse click. The mouse wheel scrolls the pane under the pointer. Use Ctrl+P to split, move, replace, resize, close or maximize it. Changes to a named layout save immediately. Use **Save layout as** before editing to keep a copy. **Reset current preset** restores a built-in layout.

Drag anywhere along a divider with a dashed grip. In **Project**, drag the vertical line to widen the file list, or the horizontal line to give Chat more rows. The active divider brightens and the footer shows both sizes. Release to keep the change, press Esc while dragging to cancel, or double-click the line to request an even split. Each gesture affects only that pair of panes or groups. An assistant layout or temporary preview stays unsaved until you use **Save layout as**.

If your terminal intercepts mouse gestures, focus a pane and use Alt + or Alt − to move its nearest divider in five percentage point steps. These actions are also in Ctrl+P.

Every split has two children and a ratio from 15 to 85 percent. A layout may contain 12 leaves, nested up to six splits deep. A main pane needs 60 columns, a tool list 28 and other rails 24. Stacked panes need eight rows each. These minimums can limit movement or prevent an even split. Smaller terminals show the focused branch and a pane index. Switch branches with Tab. Widening or lengthening the terminal restores the layout.

Try **Open dashboard Desk beside Chat** or **Open workflow Daily below Chat**. Choose above, below, to the left of or to the right of Chat. Beside defaults to the right. Press Enter to place or Esc to cancel. Chat keeps focus. The new layout stays unsaved until you save it. **Undo the last Chat move** removes the added view and returns to your previous layout.

Use **Move Chat below workflow Daily** or **Move Chat to the right of dashboard Desk** to target a visible Mod by name or exact ID. The Mod can occupy its own pane or replace a built-in pane. Ferro checks the registration, file and placement again on Enter. Duplicate or unavailable targets leave your draft intact.

Ask **Move Chat below Status** or **Move Chat to the right of Output**. Choose a single visible Project, Source, Tools, Review, Output or Status pane. Diagnostics refers to Output. The preview highlights the requested pane. Enter places Chat, Esc keeps your draft and **Undo the last Chat move** restores the previous split if the layout is unchanged.

Try **Move Chat to the right and put diagnostics underneath it**. Enter places Chat above the built-in Output pane, reusing it if present. Ferro keeps the other panes together on the left. You can also request the left side. The layout needs at least one other pane, enough space to display everything and at most one Output pane. A replacement for Output stays in place and blocks this move. Undo restores the original panes and their positions.

Preferences live in `$XDG_CONFIG_HOME/ferro-tui/settings.json` or `~/.config/ferro-tui/settings.json`. They include saved layout definitions, agent selection, model preferences, edit policy and theme. A saved generated panel can include text from a model response. Review that text before saving. The settings file excludes prompts and chat history.

## Compare files and follow errors

In Project, press Enter on a file. In Source, press **p** to pin it or return to following the file list. Press **o** to choose a file or **s** to open a second pinned file beside the first. Type part of a filename to filter either picker. Use Tab to reach a pane hidden at narrow widths. Pinned contents, searches and scroll positions are session state. Ctrl+L rereads files.

Press **/** in Source, type a phrase and press Enter. Press **n** or **N** to cycle through matching lines in that pane. Ctrl+G attaches that pane's preview. Previews are limited to 64 KiB.

In Output, click a compiler diagnostic or select it with the arrow keys and press Enter. The source title shows its line and column. Ctrl+G on a diagnostic attaches only its location and message. Press **r** to switch between diagnostics and the full transcript.

## Recent runs

F7 opens the last five completed, failed, canceled or timed-out runs in this session. Select a report with Enter or a click. During a run, select any older report and browse its diagnostics. New output and completion leave that report in place. Choose the **Live** row in F7 to return to the running command. After it finishes, the latest report is first. Press **r** in the list when idle to run the selected command again. Ferro TUI requests fresh inputs and repeats the original permission checks. Ctrl+C cancels an active tool and its child processes.

Output updates as complete lines arrive. Structured responses wait for a complete document. Short commands can finish before the first refresh. The terminal captures up to 128 KiB each of standard output and standard error. Private results stay out of generated panel bindings.

## Agent panes

Use F8 and select **Compare installed agents** when two or more providers are available. Choose a provider by name to add it beside the focused pane or return to its conversation. Wide windows fit providers side by side. Smaller windows stack or collapse them. Tab cycles through every pane.

Each installed provider has one separate read-only thread in memory. Enter sends only the focused draft. Switch panes and send another while it runs. Esc stops the focused request. Use `/new` within a pane to clear that thread. A pane can remain active when hidden. Reopen it with F8. Saving the layout saves provider choices, never messages or drafts.

Type @ in an agent pane to attach files or selected lines. Review the recipient and request before sending. Main Chat handles project commands and edit proposals. Side conversations cannot approve changes or execute suggested actions. Codex and Claude Code can inspect the trusted workspace with their configured read permissions. Ollama receives text and requires a local model.

### Ask several agents

1. In Output, highlight one diagnostic and press **Ctrl+K**. You can also start from **F8 → Ask selected agents** or Ctrl+P. In Source, the optional context is that pane’s file preview. In full Output it is the displayed transcript. In Chat, the form copies your draft and offers its attachment.
2. Type your question. **Tab** and **Shift+Tab** cycle through the editor, recipients and optional context. Press **Space** on a row or click it to change the selection. Idle agents start checked. Deselect any provider that should not see the request.
3. **Enter** previews the recipients and the entire request, including the read-only instructions. Use **PgUp** and **PgDn** to inspect it. Press **n** to revise or **y** to send. Each selected agent receives the same request without prior messages. Existing drafts stay in their original panes.
4. Press **Tab** to focus a response. **Ctrl+G** labels both providers. For a shared diagnostic, [review the answer, question, error and optional excerpt](VERIFICATION.md), then press Enter to stage them in Chat. Other completed answers stage directly. **Ctrl+X** restores the previous workspace. Confirm before replacing an existing attachment. Type your instructions and press Enter to send, or Esc to detach. You can return to the conversations with F8. Attached text cannot directly run a command or apply an edit. Proposals based on a staged answer require review even with Auto edit enabled.

### Recover an interrupted conversation

Esc in a working agent pane stops just that request. A failed or canceled turn stays visible as **Incomplete** with a local reason. Esc stops further changes to the partial reply. Neither half of that exchange enters future prompts. Incomplete replies cannot create proposals or be forwarded as completed answers. In Chat or the affected agent pane, use **Ctrl+Y** or **Ctrl+P → Restore interrupted request** to recover the most recent interrupted question and attachment. Confirm before replacing newer work. Review the restored text and press Enter to retry. A shared question restored in a single pane goes only to that agent. These transcripts and drafts last until the session ends.

## Chat commands

Type `/` at the start of a Chat draft for commands and installed Mods. Use ↑ or ↓ to choose, Tab to fill and Esc to hide suggestions. Enter runs the command you typed. An unknown command stays in the editor. Try `/mod ` followed by part of a Mod name to open its pane.

Type `@` at the start of a word to find project files. Tab inserts a reference. Repeat for more files, or type a question such as `Compare @main.ferro and @"lib/new parser.ferro"`. Delete a reference to remove it. Email addresses and words starting with `@@` stay literal.

To send an excerpt, add a one-based line number or inclusive range. Try `@basket.ferro:13`, `@basket.ferro:5-12` or `@"lib/new parser.ferro":2-4`. You can add the range immediately after Tab completes the filename. The 64 KiB limit applies to the source file. Invalid ranges stop the request. Excerpts limit attached text. A provider with workspace access can still read the project.

With file references, Enter previews the recipient, filenames and full request, including any context already attached. Use **Ctrl+K** to choose several recipients. Scroll with PgUp or PgDn, press **y** to send or **n** to keep editing. Repeated references to the same file and range share one copy. A missing or changed file stops the send so you can review again. References accept UTF-8 text from the project's `.ferro` file list, up to 64 KiB per file and 1 MiB for the full request. Hidden files and links are excluded.

Enter sends. Ctrl+N or Alt+Enter inserts a newline. The editor expands with the draft and scrolls when it reaches its share of the pane. See [Chat controls and provider details](CHAT.md). Use the arrow keys within the draft and PgUp or PgDn for history. Pasted text preserves newlines and indentation. The editor warns when input exceeds 16,384 Unicode code points.

| Command | Effect |
| --- | --- |
| `/help` · `/tools` · `/agent` | Open shortcuts, tools or the agent picker |
| `/details` | Browse earlier reports with [ and ]. Press d for all fields |
| `/model` · `/effort` | Choose settings for the current provider |
| `/find` · `/prev` · `/next` | Search questions and replies or move by exchange |
| `/open` | Preview a project location cited by the assistant |
| `/copy` · `/copy code` | Copy a completed reply or select a code block |
| `/history` · `/queue list` | Find prompts or manage follow-ups |
| `/queue pause` · `/queue resume` | Hold or recheck queued requests |
| `/queue now 2` | Review sending the second follow-up immediately |
| `/save-chat NAME` · `/resume` | Save completed exchanges locally or resume a saved Chat |
| `/new` | Clear the in-memory thread |
| `/source` · `/output` | Attach the selected preview or latest result. Esc detaches it. |
| `/check` · `/test` · `/build` | Run a compiler action, confirming code execution or writes |
| `/brief` · `/recall` | Read a memory briefing or search the local store |
| `/layout` | Open layout controls |
| `/layout REQUEST` | Ask the selected agent to propose an arrangement |
| `/review` | Preview the pending action, diff or workspace |
| `/mod new` · `/mods` | [Create or manage Mods](MODS.md) |
| `/mod NAME` | Focus a Mod by name or ID |
| `/undo` | Request restoration of the last accepted source edit |
| `/save NAME` · `/load NAME` | Name the current layout or load one |

Use `ferro-tui actions` in the shell for every built-in slash command ID. File previews include up to 64 KiB each. Discovery stops at 2,000 Ferro files and skips hidden directories, generated build folders and dependencies. The assistant receives up to 32,000 bytes of recent complete messages in addition to the current prompt and attachment.

## Generated panels

In Chat, try `/layout show the latest check and test results beside my source`. F6 renders the proposed layout with all actions inactive. Tab or Shift+Tab moves through the preview. Use the arrows to scroll. Press Enter followed by **y** to apply, **d** to discard, or Esc to keep the proposal for later. Ctrl+P → **Undo generated layout** restores the previous arrangement once.

The model can return a single fenced `ferro-ui` document. The example below puts a command panel beside a conversation.

```ferro-ui
{
  "split": "row",
  "ratio": 65,
  "a": {"pane": "chat"},
  "b": {
    "pane": "panel",
    "title": "Before a commit",
    "items": [
      {"label": "Project files", "binding": "workspace.files"},
      {"label": "Last check", "binding": "run.check"},
      {"label": "Type safety", "action": "check"},
      {"label": "Components", "action": "audit"},
      {"label": "Tests", "action": "test"}
    ]
  }
}
```

Use `row` to place panes side by side and `column` to stack them. Standard panes are `chat`, `files`, `source`, `tools`, `output`, `status` and `review`. A `panel` holds up to 24 labeled rows. Choose one of `value` for an AI note, `action` for a public command or `binding` for a local observation. Actions use the built-in permission policy. Layout documents cannot supply programs, arguments, private tools or agent panes.

The allowed bindings are `workspace.files`, `tools.ready`, `run.check`, `run.test` and `run.build`. Observations show local time and become stale after five minutes. Applying or undoing an edit immediately marks Check, Test and Build stale. Press **Ctrl+T** to check the project again. Ctrl+L refreshes files and tool discovery. Running a command updates its outcome. Rendering never launches a tool.

## Reviewing source edits

In **Review** mode, press F6 and use ← or → to choose a hunk. Space toggles inclusion. Press **p** to preview the exact resulting file. All hunks start selected. Enter followed by **y** applies the selection and **d** discards the proposal. A follow-up question leaves the pending edit, file snapshot and hunk selections intact. If a new proposal arrives, choose **y** to replace the old one or **n** to keep your current review.

Choose **F5 → Edit policy** to change permissions. **Auto edit** applies eligible edits with all hunks included after you opt in for this session. Replacements and agent handoffs still require review. On restart the saved **Review** or **Read only** setting returns. Older saved Auto edit preferences reset to Review with a notice. **Read only** disables edits and undo.

Use `/undo` in Chat or Ctrl+P → **Undo last source edit** and confirm to restore the last edit. The restore point lives in memory until used, replaced or the app exits. Applying or undoing rechecks the file, including metadata. If it changed since review or application, Ferro TUI stops to protect intervening work.

One [`ferro-mod` block](CHAT-MODS.md) can request a command from a Mod you enabled for Chat. One fenced `ferro-action` block can suggest one public action. A fenced `diff` block can propose one file edit using `--- a/path`, `+++ b/path` and numbered unified hunks. Ambiguous responses with multiple operation blocks stay in chat. The patcher rejects path traversal, links, hidden paths, new files, deletions, metadata changes, stale context and non-UTF-8 sources. Only LF-terminated source files up to 1 MiB and diffs up to 256 KiB are supported.

Try **Create a workflow called Brief using template mission-planning** in Chat. Use a built-in ID or the full title, such as **Mission planning**. Edit the local preview before pressing Ctrl+S for review.

## Plan a mission with agents

From **Project tasks**, press **Ctrl+L** to plan from search results. If you marked tasks with **Ctrl+T**, the plan uses those tasks across searches instead. Edit the objective or change recipients before review. Press Esc twice from review to return to your selection.

Try **Plan a mission from open tasks on Desk** or **Plan a mission with Codex and Claude Code from active tasks on Desk: Prioritize verification**. Choose open, active, pending or completed tasks. Quote a board name containing a colon. Review the attached titles and statuses separately from the editable planning instructions. Reopen the request if the board changes.

Type **Create a mission planning workflow called Release plan** in Chat. Fill in the objective, scope, verification and stop condition to preview a brief locally. Use ↑ and ↓ to move between fields. Ctrl+S opens a separate review of the blank workflow. Preview answers stay out of the saved Mod.

Ask **Create a workflow called Weekly from a template** to search built-in designs and saved render-only workflows together. Enter previews a fresh copy without saved defaults or current answers. Esc cancels the picker. If the source changes, reopen the picker to review the new version.

Run `ferro-tui mod starters` for the bundled workflow examples. Add `--json` for version 1 of the catalog with the form schema, stable IDs, titles, descriptions and Chat prompts. The command works offline and excludes installed Mods and answers. In Chat, type **/mod forms** to stage a prompt, customize it and preview the workflow.

From a standalone workflow pane, render the brief and choose **Ctrl+P → Plan a mission from workflow**. Adjust the instructions and recipients, then press Enter to review. Esc from the review returns to the editor. Esc again returns to the workflow. Your Chat draft stays in place.

After saving, open **Release plan**, enter the brief and render it. Return to Chat with F2 and type **Plan a mission using workflow Release plan**. To choose agents and add direction, try **Plan a mission with Codex and Claude Code using workflow Release plan: Include rollback**. Review the recipients, instructions and attached brief before sending. Render again if the workflow or its answers change.

Ask **Plan a mission: Ship offline search** to select idle agents, or **Plan a mission with Codex and Claude Code: Ship offline search**. Edit the objective and planning instructions, choose recipients, then press Enter to review before sending. The request asks for a dependency-ordered checklist with verification and a stopping condition. Existing conversation and attachments are excluded by default. Explicit file mentions use normal file review.

Focus a completed checklist reply and use **Ctrl+P → Create board from checklist**. Inspect the proposed tasks before saving a dashboard. Only that reply supplies tasks. Planning and preview do not start an execution loop.

The **Ask agents** editor grows beneath the recipient list as your question wraps. It uses the available rows before scrolling. Resize the terminal or use Tab to adjust recipients without losing your draft.

Chat and comparison prompts wrap at word boundaries where possible. Long uninterrupted text wraps between graphemes. Visual line breaks do not alter sent text. Up and Down follow the displayed rows.

When every recipient from one approved comparison has a completed checklist visible, focus a reply and use **Ctrl+P → Combine agent checklists**. The local board preview follows recipient order and keeps exact duplicates once. Different statuses for the same title or more than 32 unique tasks require choosing a smaller or consistent plan. A separate retry or follow-up is excluded. No additional agent receives the combined content.

To pick individual rows, use **Ctrl+P → Choose tasks from agents**. Search by title, status or agent. Click a row or press **Ctrl+T** to mark or unmark it. **Ctrl+U** clears the search and retains your marks. Choose one status per task and press **Enter** to preview the board in marking order. Agent names remain in the picker. Only the selected titles and statuses enter the board.

To extend an existing dashboard, mark tasks in **Agent tasks** and press **Tab**. Search for a dashboard and press **Enter** to preview the addition. **Esc** returns to your marked tasks and search. Ferro checks the agent replies and the saved dashboard again. **Ctrl+Z** removes the entire addition in the draft. Saving requires a separate review.
