# Ferro TUI component roadmap

The workspace controls shipped in [0.3.0](https://github.com/Helms-AI/ferro-tui/releases/tag/v0.3.0). Version 0.4.0 added task history, dashboards, selective review and independent agent panes. Version 0.5.0 connects these controls in one review workflow.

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

## Comparison and recovery in 0.5.0

| Component | How to try it |
| --- | --- |
| [Ask selected agents](WORKSPACE.md#ask-several-agents) | Select a diagnostic, press Ctrl+K, choose recipients and preview exactly what each will receive. |
| [Bring a reply to Chat](WORKSPACE.md#agent-panes) | Press Ctrl+G in an agent pane. Check the source and destination before sending your instructions. |
| [Interrupted requests](WORKSPACE.md#recover-an-interrupted-conversation) | Stop a request with Esc. Use Ctrl+Y to inspect the recovered draft. Ask a follow-up and reopen F6 to check your hunk selections. |
| [Session permissions](WORKSPACE.md#reviewing-source-edits) | Enable Auto edit in F5. Restart and check that the prior Review or Read only setting returns. |
| [Run history](WORKSPACE.md#recent-runs) | Open an older report while a command runs. Use F7 to return to live output. |

See the [implementation plan](PLAN.md#next-milestones) for longer-term platform work.
