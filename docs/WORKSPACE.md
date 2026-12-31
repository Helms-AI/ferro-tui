# Working in Ferro TUI

**Chat** combines an assistant and a summary of the open folder. **Project** docks a file list beside the source and conversation. **Tools** puts the action list beside project status and command output. The views share the same file selection, conversation and most recent result.

## Layouts

Focus a pane with Tab or a mouse click. The mouse wheel scrolls the pane under the pointer. Use Ctrl+P to split, move, replace, resize, close or maximize it. Changes to a named layout save immediately. Use **Save layout as** before editing to keep a copy. **Reset current preset** restores a built-in layout.

Drag anywhere along a divider with a dashed grip. In **Project**, drag the vertical line to widen the file list, or the horizontal line to give Chat more rows. The active divider brightens and the footer shows both sizes. Release to keep the change, press Esc while dragging to cancel, or double-click the line to request an even split. Each gesture affects only that pair of panes or groups. An assistant layout or temporary preview stays unsaved until you use **Save layout as**.

If your terminal intercepts mouse gestures, focus a pane and use Alt + or Alt − to move its nearest divider in five percentage point steps. These actions are also in Ctrl+P.

Every split has two children and a ratio from 15 to 85 percent. A layout may contain 12 leaves, nested up to six splits deep. A main pane needs 60 columns, a tool list 28 and other rails 24. Stacked panes need eight rows each. These minimums can limit movement or prevent an even split. Smaller terminals show the focused branch and a pane index. Switch branches with Tab. Widening or lengthening the terminal restores the layout.

Preferences live in `$XDG_CONFIG_HOME/ferro-tui/settings.json` or `~/.config/ferro-tui/settings.json`. They include saved layout definitions, agent selection, model preferences, edit policy and theme. A saved generated panel can include text from a model response. Review that text before saving. The settings file excludes prompts and chat history.

## Chat commands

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
| `/save NAME` · `/load NAME` | Name the current layout or load one |

Use `ferro-tui actions` in the shell for every built-in slash command ID. File previews include up to 64 KiB each. Discovery stops at 2,000 Ferro files and skips hidden directories, generated build folders and dependencies. The assistant receives up to 32,000 bytes of recent complete messages in addition to the current prompt and attachment.

## Generated panels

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
      {"label": "Type safety", "action": "check"},
      {"label": "Components", "action": "audit"},
      {"label": "Tests", "action": "test"}
    ]
  }
}
```

Use `row` to place panes side by side and `column` to stack them. Standard panes are `chat`, `files`, `source`, `tools`, `output`, `status` and `review`. A `panel` holds up to 24 labeled rows. A row can display a static `value` or reference a public `action` ID. An action uses the built-in command and permission policy. Layout documents cannot supply a program, arguments or a private tool. Text values are model output, not live telemetry.

One fenced `ferro-action` block can suggest one public action. A fenced `diff` block can propose one file edit using `--- a/path`, `+++ b/path` and numbered unified hunks. Ambiguous responses with multiple operation blocks stay in chat. The patcher rejects path traversal, links, hidden paths, new files, deletions, metadata changes, stale context and non-UTF-8 sources. Only LF-terminated source files up to 1 MiB and diffs up to 256 KiB are supported.
