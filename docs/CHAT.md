# Chat in Ferro TUI

Open **F2** and try `Compare @basket.ferro and @shipping.ferro` with filenames from your own project. Type **@** to browse and **Tab** to insert. Review the recipient, files and full prompt before sending. See the [context limits and file rules](WORKSPACE.md#chat-commands).

## Compose and follow up

- **Enter** sends. **Ctrl+N** or **Alt+Enter** adds a line. The composer expands while leaving room for the conversation.
- Type **/** to find commands and installed Mods. Choose with ↑ and ↓, fill with **Tab** and press **Enter** to run. **Esc** closes suggestions.
- Press ↑ on the first line for earlier prompts. Press ↓ to return to your draft. **Ctrl+R** searches user prompts in the current Chat. Select one with **Enter** to edit it. **Esc** leaves the original alone.
- Type a plain follow-up while the assistant works and press **Enter** to queue it. Up to eight can wait. Files and actions require a separate review. **Esc** stops the current request.
- **Ctrl+Y** restores an interrupted request first, otherwise it edits the first queued message. Use `/queue` to retrieve a single message. With several messages, choose with ↑ and ↓, change the order with ← and →, edit with **Enter**, or remove with **Ctrl+D** and confirmation.
- A cancellation, error, pending decision, newer draft, open menu or changed provider settings can pause the queue. Restore a paused message to review and send it yourself.
- Ask the assistant to use a [Chat-enabled Mod](CHAT-MODS.md). **F6** opens review. The local result appears in Chat. Full check results remain in **F7**.

## Inspect an agent

Use **F5 → Provider details**, **Ctrl+P → Provider details** or `/details` in Chat. For a particular provider use `/details codex`, `/details claude` or `/details ollama`. Arrow left and right or Tab browses detected providers without changing the recipient. Scroll with ↑ and ↓, Page Up, Page Down, Home or End. **v** checks the displayed executable with `--version`. **Esc** closes the view.

Settings show the configured model, reasoning effort when applicable, Chat edit policy, CLI access, reply format, eligible Mods and CLI path. **Main Chat** and **Side pane** each show their own most recent request. A CLI default is a setting. A reported model comes from an event. A missing value is unknown. Zero means the provider supplied zero. Tool calls are counted from observed starts.

| Provider | What may appear during and after a turn |
| --- | --- |
| Codex | Completed messages, read/search activity, tool count, input, cached, output and reasoning tokens. Model and effort appear if supplied. |
| Claude Code | Streaming messages, model, version, tools, permissions, effort, tier, tokens, cache reads and writes, model limits, web searches, cost in USD, turn count, API and total duration, per-model usage and reported rate or overage windows with local reset times. |
| Ollama | Streaming text, selected local model, architecture, parameter count, quantization, advertised context limit and embedding size from the local model inspection. |

The view omits raw commands, account identifiers, private reasoning and credentials. It shows available request metadata. It cannot infer a subscription balance, billed amount or remaining context from a token count. A single model's identical totals appear once. The current adapters start a new CLI process per request.

## Save a conversation on this device

Use `/save-chat NAME` and confirm. **This writes plain text** under the Ferro TUI configuration directory, in `conversations/<scope>/NAME.json`. The directory is private and files use mode 0600. Only completed main Chat exchanges are included. Messages may still quote private content. Attachment bodies, local result records, queued drafts, pending actions and approvals are excluded. Saved layouts use `/save` separately.

Use `/resume` to list saves for this project and provider, or `/resume NAME` to select one. Review the replacement prompt. Resuming makes no provider request. A later send uses recent history as context and edits require review. No CLI session is restored. Use `/new` to clear the in-memory thread. Saved files remain until you remove them.
