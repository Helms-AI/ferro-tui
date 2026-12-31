# Ferro TUI component roadmap

The workspace controls shipped in [0.3.0](https://github.com/Helms-AI/ferro-tui/releases/tag/v0.3.0). Version 0.4.0 completes the component roadmap with task history, live dashboards, selective edit review and independent agent panes.

## Workspace controls in 0.3.0

| Component | How to try it |
| --- | --- |
| [Docking](WORKSPACE.md#layouts) | Drag a pane title to another pane’s edge or drop in the center to swap. Ctrl+P offers the same actions with keyboard placement. |
| Compact actions | Select a tool or panel action at 40 × 14. The footer indicates what Enter will do or how to make a missing tool available. |
| [Multiline messages](WORKSPACE.md#chat-commands) | Paste a prompt or use Ctrl+N for a newline. The editor grows to four lines, keeps the cursor visible, deletes combined characters as a unit and warns on truncation. |
| [Independent source views](WORKSPACE.md#compare-files-and-follow-errors) | Press s to compare files. Search each one with / and cycle matches with n or N. Change focus, resize the window and restore it. Each view keeps its place. |
| [Diagnostic navigation](WORKSPACE.md#compare-files-and-follow-errors) | Click an error to reveal the source line and column. Ctrl+G attaches one message. The reader declines missing files, links and locations outside the project. |

## Tools and review in 0.4.0

| Component | How to try it |
| --- | --- |
| [Streaming and history](WORKSPACE.md#recent-runs) | Follow live output or cancel the process group. F7 shows five bounded reports with duration and outcome. Rerunning rechecks permissions. |
| [Generated layout previews](WORKSPACE.md#generated-panels) | F6 shows an inactive preview. Tab through the panes. Apply, discard or keep the proposal for later. Undo restores the prior layout. |
| [Read-only bindings](WORKSPACE.md#generated-panels) | Show file counts, tool readiness or a recent compiler outcome. Check the observation time and stale state. AI notes are labeled separately. |
| [Source edit review](WORKSPACE.md#reviewing-source-edits) | Select hunks with Space and inspect the result with p. Apply and undo both check the file again before writing. |
| [Concurrent assistants](WORKSPACE.md#agent-panes) | F8 compares installed agents. Drafts, answers and cancellation stay separate. Only the main Chat can propose executable actions or edits. |

See the [implementation plan](PLAN.md#next-milestones) for longer-term platform work.
