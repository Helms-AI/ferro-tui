# Chat in Ferro TUI

Open **F2** and try `Compare @basket.ferro and @shipping.ferro` with filenames from your own project. Type **@** to browse and **Tab** to insert. Review the recipient, files and full prompt before sending. See the [context limits and file rules](WORKSPACE.md#chat-commands).

## Share a saved layout

Type `Preview layout Chat` or press **Tab** on a search result in `Show my layouts`. The preview shows pane positions without opening files, rendering private content or launching agents. Use **Tab** and **Shift+Tab** to visit each pane, including panes hidden at narrow widths. **Esc** returns to your draft or filtered list.

Try `Show my layouts`, then `Export layout Chat to team.json`. Edit the destination and press **Enter** to inspect the path and the full version 1 document. Confirm to create a new file. Existing files are never replaced. The document includes the saved arrangement, pane IDs, static panel notes and any public check, test or build controls. Read notes before sharing. It omits live pane state, conversation text, local bindings and permissions.

On another machine, type `Import layout team.json as Morning Review` or `Import layout` to enter the path. Review the new name and panes. Approval adds a layout without opening it. Open it separately with `/load Morning Review`. Existing names cannot be replaced. Imports reference local agents and Mods by ID and never install them. Files must be regular JSON files up to 64 KiB.

The import preview lists unavailable dependencies from the local catalog. To check again later, type `Inspect layout Morning Review`. This checks pane bindings, referenced Mods, installed agents and public project controls without opening the layout, loading any file or starting an agent.

If the check flags an unavailable Mod, try `Repair layout Agent room: Replace Mod missing-monitor with release-gate`. Use exact Mod IDs. Choose a new layout name and review every affected pane and remaining issue. Approval saves a separate copy without opening it. The original remains available.

For an uninstalled agent, try `Repair layout Agent room: Replace agent Claude Code with Codex`. The replacement must be installed and the built-in agent pane must be available. Ferro rejects duplicate panes for the replacement agent. Saving the copy starts no session and transfers no messages.

## Compare answers

Type `Ask Codex and Claude Code: Compare the failure modes.` or `Ask agents: Suggest a regression test.` to select all idle agents. Review the recipients and edit the question. Existing context starts unchecked. Review any explicit file references before confirming. Press **Enter** for a preview, then **y** to send the question without conversation history. Cancel to keep the draft.

To compare a saved workflow, open it, fill the form and render the brief. In **F2**, try `Ask agents using workflow Release gate: What is missing?` or name specific recipients. The rendered result starts checked in place of your usual attachment. Uncheck it to ask without context. File mentions inside the result remain plain text. If the form or its output changes, render it again before asking.

For a saved task, try `Ask agents about task Review API on Project board: What should we test?`. Name specific recipients if you prefer. The attachment contains only that task’s title and status. Uncheck **Project task** to omit it. Review the exact prompt before sending. An edited dashboard requires a fresh review. No task status changes when you ask a question.

## Compose and follow up

- **Enter** sends. **Ctrl+N** or **Alt+Enter** adds a line. The composer expands while leaving room for the conversation.
- Pasting preserves indentation and tabs. Tabs display as four spaces. Move by word with **Alt+B** and **Alt+F** or **Alt+←** and **Alt+→**. Delete the preceding word with **Alt+Backspace** or the following word with **Alt+D**.
- **Ctrl+Z** undoes draft changes. **Alt+Y** redoes them. One paste or **Ctrl+U** clear takes one undo step. Each editor remembers up to 32 changes. Use `/undo` for a source edit.
- Type **/** to find commands and installed Mods. Choose with ↑ and ↓, fill with **Tab** and press **Enter** to run. **Esc** closes suggestions.
- Press ↑ on the first line for earlier prompts. Press ↓ past the last recalled prompt to restore the unsent text and cursor, even if you moved within the recalled message. **Ctrl+R** searches user prompts in the current Chat. Select one with **Enter** to edit it. **Esc** leaves the original alone.
- Type a plain follow-up while the assistant works and press **Enter** to queue it. Up to eight can wait. Files and actions require a separate review. **Esc** stops the current request.
- Ask the assistant to use a [Chat-enabled Mod](CHAT-MODS.md). **F6** opens review. The local result appears in Chat. Full check results remain in **F7**.

## Manage follow-ups

While a reply runs, **Enter** queues a plain message. Use `/queue list` for an ordered list, even with just one message. The shorter `/queue` opens a single item for editing or lists several. **Ctrl+Y** restores an interrupted request first, otherwise it edits the first queued message.

| Action | In the list | In Chat |
| --- | --- | --- |
| Choose and edit a message | ↑ or ↓ then Enter | `/queue` |
| Change the order | ← or → | |
| Remove a message | Ctrl+D and confirm | |
| Pause or resume | p | `/queue pause` or `/queue resume` |
| Send a correction now | s and confirm | `/queue now 2` selects the second message |

During an edit, **Esc** restores the original message, its place in the queue and any draft you set aside. **Enter** updates the queue while the agent works. When the agent is idle, **Enter** sends the edited message if settings and review state still allow it.

**Send now** shows the recipient and message before interrupting the running reply. Confirm with **y** or decline with **n**. The selected follow-up waits for cancellation to finish. Other messages stay paused. If the reply ends before confirmation, review the selection again.

A paused queue shows its reason. Finish pending reviews, remove new attachments, finish your draft or restore the original provider settings before resuming. New messages added to a paused queue also wait. Help and provider details temporarily defer delivery after a successful reply. Closing either with Esc rechecks the send conditions. An explicit pause still holds.

After cancellation, partial text stays visible and late chunks are ignored. Recognized failures show a recovery hint. Incomplete exchanges stay out of subsequent prompts.

## Read and copy answers

A muted line under a completed answer shows the reported model, input and output tokens, cache usage, rounded duration and cost as space permits. Codex counts cached tokens within input. Claude Code reports separate cache reads and writes. Costs below one cent display as `<$0.01` when positive. Inspect the turn to see the precise amounts. Missing figures stay hidden. **Message** marks a provider report covering one message within a request. Only the provider's final totals count as request-wide usage. Canceled and failed turns stay incomplete. Reports are local and excluded from prompts, saved conversations and copied replies.

Use **Ctrl+S** or `/find shipping` to search questions and replies in the focused pane. Move between matching passages with ↑, ↓ or Enter. **Esc** restores your draft and reading position. Press **Alt+↑** and **Alt+↓** or use `/prev` and `/next` to move between questions.

Click an underlined project location in a completed reply or use `/open` to list citations from that conversation. References such as `lib/cart.ferro:13`, `lib/cart.ferro:13:5` and `lib/cart.ferro#L13` resolve inside the project. You can also enter `/open lib/cart.ferro:13` directly for a cited line. **Esc** returns to the conversation. **Enter** opens Source after checking the file again.

Scroll with **PgUp** and **PgDn**. The view holds your reading position while more text arrives. Use **Ctrl+End** or **Ctrl+P → Jump to latest** to follow the stream again. Sending a new message returns to the latest turn.

When previous messages exceed the history budget, a line above the composer indicates how many are omitted or shortened. The TUI keeps up to 30 messages per thread and sends up to 32,000 bytes of recent complete history. An oversized latest reply contributes a marked excerpt from its beginning and end. The transcript keeps the full reply while it remains in history.

Use `/copy` to copy the last completed reply from the current pane with its original Markdown. Use `/copy code` for just the code. It opens a numbered list if there are several blocks. Use `/copy code 2` to select the second directly. Only an explicit command or menu selection writes to the clipboard. macOS uses the system clipboard. On Linux the terminal must allow clipboard requests and may ignore them.

## Configure a provider

Check the line above your draft for the next request's recipient, model and reasoning effort when supported. **CLI default** leaves model selection to the provider. A reported model under an earlier reply describes that request only. Narrow panes hide effort first. Open `/details` to see the full configuration.

Use `/model` for the CLI default, your configured model, recently reported models and custom input. Use `/model NAME` to set a name or `/model default` to reset it. The TUI checks the name before saving. The CLI determines whether that model is available to your account.

Use `/effort` to see choices for Codex or Claude Code, or set one directly with `/effort low`. Each provider remembers its own choice. The previous shared setting remains a fallback until changed. Ollama has no effort control. The active model may support only some settings.

In an agent pane, `/find`, `/prev`, `/next`, `/open`, `/model`, `/effort`, `/details`, `/copy`, `/help` and `/new` run locally. An unknown slash command stays in the editor for correction.

## Inspect an agent

Use **F5 → Provider details**, **Ctrl+P → Provider details** or `/details` in Chat. For a particular provider use `/details codex`, `/details claude` or `/details ollama`. Arrow left and right or Tab browses detected providers without changing the recipient. Scroll with ↑ and ↓, Page Up, Page Down, Home or End. **Esc** closes the view.

The overview shows selected settings and the provider's reported values. Each request keeps its own model and effort choices from the time it started, even if you change them later. **CLI default** leaves the choice to the CLI. **Not reported** means the provider omitted that value.

Press **d** to switch between **Overview** and **All fields**. The expanded view includes available per-model breakdowns, API timing, tools, permissions, rate details and local model metadata. The selected provider and turn stay in place. Press **v** to check the CLI version when the executable is available.

The current request appears first. Use **[** for older turns and **]** for newer ones. At the newest position, **Main Chat** and **Side pane** show their most recent requests separately. The inspector marks running, complete, failed and canceled turns. Counts on unfinished turns can be partial. Codex labels cached tokens included in its input. Claude Code shows cache reads and writes separately.

A reported limit warning appears above the composer with its reset time when provided. An updated normal status or elapsed reset clears the warning. Without a reset time the warning expires after one hour. A provider error gives the next step when the CLI identifies sign-in, throttling, a model problem or a timeout.

Settings show the configured model, reasoning effort when applicable, Chat edit policy, CLI access, reply format, eligible Mods and CLI path. A CLI default is a setting. A reported model comes from an event. A missing value is unknown. Zero means the provider supplied zero. Tool calls are counted from observed starts.

| Provider | What may appear during and after a turn |
| --- | --- |
| Codex | Completed messages, read/search activity, tool count, input, cached, output and reasoning tokens. Model and effort appear if supplied. |
| Claude Code | Streaming messages, model, version, tools, permissions, effort, tier, tokens, cache reads and writes, model limits, web searches, cost in USD, turn count, API and total duration, per-model usage and reported rate or overage windows with local reset times. |
| Ollama | Streaming text, selected local model, architecture, parameter count, quantization, advertised context limit and embedding size from the local model inspection. |

The view omits raw commands, account identifiers, private reasoning and credentials. It shows available request metadata. It cannot infer a subscription balance, billed amount or remaining context from a token count. A single model's identical totals appear once. The current adapters start a new CLI process per request.

## Save a conversation on this device

Use `/save-chat NAME` and confirm. **This writes plain text** under the Ferro TUI configuration directory, in `conversations/<scope>/NAME.json`. The directory is private and files use mode 0600. Only completed main Chat exchanges are included. Messages may still quote private content. Attachment bodies, local result records, queued drafts, pending actions and approvals are excluded. Saved layouts use `/save` separately.

Use `/resume` to list saves for this project and provider, or `/resume NAME` to select one. Review the replacement prompt. Resuming makes no provider request. A later send uses recent history as context and edits require review. No CLI session is restored. Use `/new` to clear the in-memory thread. Saved files remain until you remove them.
