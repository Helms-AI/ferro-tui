# Checking and sharing results

Run **Ctrl+T** for a fresh project check. **F7** keeps the last five reports in the current session, including the complete diagnostics behind a filtered Mod view. Opening a report leaves its original time, messages and output intact.

## When a result says Stale

Ferro records the project revision when a tool starts. Saving or undoing an edit invalidates earlier Check, Test and Build reports. An external edit can also invalidate a result while the tool is running.

| Action | What Ferro checks |
| --- | --- |
| **Ctrl+L** | Refreshes the project file list, source panes and tool paths. |
| **F7** or **Ctrl+X** | Checks for external changes before listing runs or restoring the workspace. |
| **Ctrl+G** or **Ctrl+K** | Checks that the selected result still matches the project or Mod. |
| Send from Chat or approve a comparison | Checks direct local context again, including attachments restored after interruption. |

If a check is stale, **Ctrl+T** runs a new one. Run Test or Build separately when you need a new report for that action. Reading history, refreshing the workspace and editing a field never launch an executable.

A stale diagnostic stays readable in **F7**. Ferro blocks sharing it with newer source. If a staged attachment changes, the draft stays in Chat. Press **Esc** to detach the old result and **Ctrl+G** on the fresh one to attach it. An approved [agent handoff](VERIFICATION.md) keeps the original conversation snapshot, including only the parts you chose.

## Mod forms

- After running **Greeting** once, change the name. The preview updates in memory as you type or paste. Sharing uses the new greeting.
- Run **Project checks** with a filter, edit the source, then press **Ctrl+T**. The Mod applies its current filter to the new report. A clean check shows **Checks passed** or **No failures** when **Failures only** is on.
- Editing the inputs of an executable Mod marks its old result stale. Select the action again and review its arguments before running it.

## What the project revision covers

Ferro compares relative paths, file identities, sizes, modification times and filesystem change times for the same regular `.ferro` files available in the file picker. A replacement can invalidate a report even if the new file has the same text. The picker indexes up to 2,000 files and skips links, hidden entries and the `target`, `node_modules`, `dist`, `vendor` and `build` directories. For changes outside that scope, including compiler or dependency updates, run a fresh check yourself.
