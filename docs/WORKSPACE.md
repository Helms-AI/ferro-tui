# Working in Ferro TUI

**Chat** combines an assistant and a summary of the open folder. **Project** docks a file list beside the source and conversation. **Tools** puts the action list beside project status and command output. The views share the same file selection, conversation and most recent result.

## Layouts

Drag a pane title to the edge of another pane to dock it there. Drop in the center to exchange positions. The destination indicates the result before release. Press Esc to cancel. In Ctrl+P, choose a docking direction or **Swap with a pane**, cycle targets with Tab and press Enter. If the panes cannot fit, enlarge the terminal or pick another target.

Focus a pane with Tab or a mouse click. The mouse wheel scrolls the pane under the pointer. Use Ctrl+P to split, move, replace, resize, close or maximize it. Changes to a named layout save immediately. Use **Save layout as** before editing to keep a copy. **Reset current preset** restores a built-in layout.

Drag anywhere along a divider with a dashed grip. In **Project**, drag the vertical line to widen the file list, or the horizontal line to give Chat more rows. The active divider brightens and the footer shows both sizes. Release to keep the change, press Esc while dragging to cancel, or double-click the line to request an even split. Each gesture affects only that pair of panes or groups. An assistant layout or temporary preview stays unsaved until you use **Save layout as**.

If your terminal intercepts mouse gestures, focus a pane and use Alt + or Alt − to move its nearest divider in five percentage point steps. These actions are also in Ctrl+P.

Every split has two children and a ratio from 15 to 85 percent. A layout may contain 12 leaves, nested up to six splits deep. A main pane needs 60 columns, a tool list 28 and other rails 24. Stacked panes need eight rows each. These minimums can limit movement or prevent an even split. Smaller terminals show the focused branch and a pane index. Switch branches with Tab. Widening or lengthening the terminal restores the layout.

Preferences live in `$XDG_CONFIG_HOME/ferro-tui/settings.json` or `~/.config/ferro-tui/settings.json`. They include saved layout definitions, agent selection, model preferences, edit policy and theme. A saved generated panel can include text from a model response. Review that text before saving. The settings file excludes prompts and chat history.

## Compare files and follow errors

In Project, press Enter on a file. In Source, press **p** to pin it or return to following the file list. Press **o** to choose a file or **s** to open a second pinned file beside the first. Type part of a filename to filter either picker. Use Tab to reach a pane hidden at narrow widths. Pinned contents, searches and scroll positions are session state. Ctrl+L rereads files.

Press **/** in Source, type a phrase and press Enter. Press **n** or **N** to cycle through matching lines in that pane. Ctrl+G attaches that pane's preview. Previews are limited to 64 KiB.

In Output, click a compiler diagnostic or select it with the arrow keys and press Enter. The source title shows its line and column. Ctrl+G on a diagnostic attaches only its location and message. Press **r** to switch between diagnostics and the full transcript.

## Recent runs

F7 opens the last five completed, failed, canceled or timed-out runs in this session. Select a report with Enter or a click. Press **r** in the list to run the command again. Ferro TUI requests fresh inputs and repeats the original permission checks. Ctrl+C cancels an active tool and its child processes.

Output updates as complete lines arrive. Structured responses wait for a complete document. Short commands can finish before the first refresh. The terminal captures up to 128 KiB each of standard output and standard error. Private results stay out of generated panel bindings.

## Agent panes

Use F8 and select **Compare installed agents** when two or more providers are available. Choose a provider by name to add it beside the focused pane or return to its conversation. Wide windows fit providers side by side. Smaller windows stack or collapse them. Tab cycles through every pane.

Each installed provider has one separate read-only thread in memory. Enter sends only the focused draft. Switch panes and send another while it runs. Esc stops the focused request. Use `/new` within a pane to clear that thread. A pane can remain active when hidden. Reopen it with F8. Saving the layout saves provider choices, never messages or drafts.

The main Chat handles attachments, commands and edit proposals. Side conversations cannot approve changes or execute suggested actions. Codex and Claude Code can inspect the trusted workspace with their configured read permissions. Ollama receives text and requires a local model.

## Chat commands

Enter sends. Ctrl+N or Alt+Enter inserts a newline. The editor grows to four lines, then scrolls with the cursor. Use the arrow keys within the draft and PgUp or PgDn for history. Pasted text preserves newlines. The editor warns when input exceeds 16,384 Unicode code points.

| Command | Effect |
| --- | --- |
| `/help` · `/tools` · `/agent` | Open shortcuts, tools or the agent picker |
| `/new` | Clear the in-memory thread |
| `/source` · `/output` | Attach the selected preview or latest result. Esc detaches it. |
| `/check` · `/test` · `/build` | Run a compiler action, confirming code execution or writes |
| `/brief` · `/recall` | Read a memory briefing or search the local store |
| `/layout` | Open layout controls |
| `/layout REQUEST` | Ask the selected agent to propose an arrangement |
| `/review` | Preview the pending action, diff or workspace |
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

The allowed bindings are `workspace.files`, `tools.ready`, `run.check`, `run.test` and `run.build`. Observations show local time and become stale after five minutes. Ctrl+L refreshes files and tool discovery. Running a command updates its outcome. Rendering never launches a tool.

## Reviewing source edits

In **Review** mode, press F6 and use ← or → to choose a hunk. Space toggles inclusion. Press **p** to preview the exact resulting file. All hunks start selected. Enter followed by **y** applies the selection and **d** discards the proposal. **Auto edit** skips selection and applies all hunks. **Read only** disables edits and undo.

Use `/undo` in Chat or Ctrl+P → **Undo last source edit** and confirm to restore the last edit. The restore point lives in memory until used, replaced or the app exits. Applying or undoing rechecks the file, including metadata. If it changed since review or application, Ferro TUI stops to protect intervening work.

One fenced `ferro-action` block can suggest one public action. A fenced `diff` block can propose one file edit using `--- a/path`, `+++ b/path` and numbered unified hunks. Ambiguous responses with multiple operation blocks stay in chat. The patcher rejects path traversal, links, hidden paths, new files, deletions, metadata changes, stale context and non-UTF-8 sources. Only LF-terminated source files up to 1 MiB and diffs up to 256 KiB are supported.
