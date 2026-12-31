# Ferro TUI component roadmap

## Current baseline

Ferro TUI 0.2.0 has [draggable dividers](WORKSPACE.md#layouts), named layouts, seven themes and keyboard and mouse navigation. The assistant can propose a public tool action, a layout with static text and action rows, or a patch to one existing Ferro file. Review displays a text preview.

The following candidates are ranked within each stage. They describe proposed work beyond moving dividers.

## Quick wins

1. **Keep action cues visible.** Show the actual action and its availability for the selected tool or generated row, even when a narrow pane cannot fit the secondary label. At 40 × 14, a user can tell a missing tool from an available one and identify what Enter will do.
2. **Make pasted prompts legible.** Let Message grow to four lines and scroll longer input within the field. Preserve pasted newlines, keep the cursor visible and delete a combined character or emoji in one keystroke. Show an explicit warning when a paste exceeds the input limit.

## Workflow improvements

3. **Keep each pane's place.** Give each source pane its own pinned file, search and scroll position. Open two files side by side, switch focus, shrink the terminal and restore it. Both panes should return to their previous lines.
4. **Make diagnostics navigable.** Retain the compiler's file, line, column and message fields. Enter on an error opens its workspace file at the reported location. Users can attach just that diagnostic to Chat. Missing files and paths outside the workspace produce a clear message.
5. **Keep recent tool results.** Stream output while a command runs. Retain the last five bounded results in memory with duration, outcome and a rerun action. Canceling must stop the process group. Reruns must respect the original approval policy.

## Advanced components

6. **Preview generated layouts.** Render a proposed arrangement at the current terminal size in Review. Its buttons stay inactive until approval. Rejecting leaves the workspace untouched. Undo restores the prior layout without changing another saved preset.
7. **Show live facts in generated panels.** Let a panel bind to approved read-only values such as the latest check result. Show the observation time and mark stale data. Label model-supplied text separately. Rendering a panel must never launch a command.
8. **Review individual changes.** Let users select diff hunks, preview the resulting file and undo an accepted edit. Recheck the file before applying or undoing. An intervening change must leave the user's work intact.
