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

## Mods and verification in 0.6.0

| Component | How to try it |
| --- | --- |
| [Mod authoring](MODS.md) | Type `/mod new` in Chat. Pick a template or ask a provider for a form. Save and edit in the same session. |
| [Provider bindings](MODS-FORMAT.md) | Inspect new CLI companions and generated bindings in F9. |
| [Markdown](MARKDOWN.md) | Ask for a table in both agent panes, then drag their divider. |
| [Verification](VERIFICATION.md) | Apply a fix, check with Ctrl+T, undo and check again. |
| [Handoff and return](VERIFICATION.md) | Compare a diagnostic. Preview what to stage with Ctrl+G and restore the workspace with Ctrl+X. |

## Chat actions and review in 0.7.0

| Component | How to try it |
| --- | --- |
| [Conversation review](VERIFICATION.md) | Follow up on a staged answer and inspect the second-turn edit in F6. |
| [Result freshness](RESULTS.md) | Edit a file outside Ferro and refresh. Compare the stale F7 report with a Ctrl+T recheck. |
| [Provider repair](MODS-FORMAT.md) | Inspect or repair one provider binding from F9 while other providers remain available. |
| [Live forms](MODS.md) | Reorder two actions while typing and check the Enter label. |
| [Chat actions](CHAT-MODS.md) | Enable a Mod in F9, ask Chat to run it and review the inputs in F6. |

## Chat in 0.8.0

| Component | How to try it |
| --- | --- |
| [Composer](CHAT.md) | Type a multiline prompt, use / or @ and search prompts with Ctrl+R. |
| [Provider details](CHAT.md#inspect-an-agent) | Run Ctrl+K with two agents, then inspect both from Ctrl+P. |
| [Follow-ups](CHAT.md#compose-and-follow-up) | Queue a question while the assistant works and edit with Ctrl+Y. |
| [Local history](CHAT.md#save-a-conversation-on-this-device) | Save a Chat, restart and resume in the same project. |
| [Mod review](CHAT-MODS.md) | Correct a field and inspect the local verdict after the run. |

## Turn reports and reading controls in 0.9.0

| Component | How to try it |
| --- | --- |
| [Turn reports](CHAT.md#inspect-an-agent) | Ask a follow-up and press [ in /details. Compare the two requests. |
| [Reading and copying](CHAT.md#read-and-copy-answers) | Scroll up while an answer streams, jump back with Ctrl+End and choose a code block with /copy code. |
| [Provider settings](CHAT.md#configure-a-provider) | Set /effort low in one agent pane. Inspect the other pane's effort choice. |

## Working with conversations in 0.10.0

| Component | How to try it |
| --- | --- |
| [Draft editing](CHAT.md#compose-and-follow-up) | Paste an indented example, undo with Ctrl+Z and redo with Alt+Y. Recall a prompt and return to the original draft with ↓. |
| [Navigation](CHAT.md#read-and-copy-answers) | Find a phrase with Ctrl+S, move to another match and press Esc. Use Alt+↑ to revisit the previous question. |
| [Source references](WORKSPACE.md#chat-commands) | In an agent pane, complete a filename with Tab, add a line range and review the excerpt. Open a cited line with /open. |
| [Provider settings](CHAT.md#configure-a-provider) | Compare the model and effort above each draft with the provider's actual report under its last reply. |

## Managing follow-ups in 0.11.0

| Component | How to try it |
| --- | --- |
| [Queue](CHAT.md#manage-follow-ups) | Send two follow-ups during a reply. Open /queue list and press p to pause. Edit an item and use Esc to restore it. |
| [Interruption](CHAT.md#manage-follow-ups) | Select a follow-up and press s. Check the recipient and message before confirming the interruption. |
| [Provider reports](CHAT.md#inspect-an-agent) | With /details open, press [ for a previous turn. Compare requested and reported settings. Press d for all fields. |

See the [implementation plan](PLAN.md#next-milestones) for longer-term platform work.
