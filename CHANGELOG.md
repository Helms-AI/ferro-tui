# Changelog

## [Unreleased]

## [0.12.0] - 2027-01-02

- Analyze layers, Audit components and Check contracts ask the Ferro Architect app over MCP. Setup no longer installs the old `ferro-architect` program.
- The develop build of this product can start with a copy of your data.
- Previews: a preview of Ferro TUI has its own settings folder, and its version names the branch and commit.
- Releases hold one archive per platform. The installer checks and unpacks the right one.

## [0.11.0]

- Canceled replies stop at the last visible text. Chat keeps the reason a reply ended and a recovery hint for recognized failures.
- Manage follow-ups with `/queue list`. Pause and resume deliberately, restore an edit with Esc, or confirm an immediate correction with `/queue now 2`.
- See why a queue is paused. If a successful reply finishes while you read Help or provider details, closing the view rechecks the queue before continuing.
- Review each turn's requested model and effort alongside reported values. Open `/details` and press **d** for all available fields.
- Read cache counts, rounded cost and elapsed time below completed replies. Precise values remain in the inspector.

## [0.10.0]

- Paste indented code, navigate and delete words, and undo or redo draft edits. Come back to your unsent draft after browsing earlier prompts.
- Search questions and replies in the focused pane. Navigate by exchange with Alt+↑ and Alt+↓.
- Attach files from an agent pane or share selected lines in any Chat request. Check the excerpt and recipient before sending.
- See the provider, configured model and supported effort setting at the composer. Use `/details` for provider reports.
- Click a cited project location or use `/open` to inspect it. Return to the conversation with Esc.

## [0.9.0]

- Read a compact usage summary beneath each completed reply. Browse individual turn reports in `/details` with **[** and **]**. Request data comes first, including provider-specific cache counts and timing.
- Distinguish Claude message usage from final request totals. Valid metrics survive malformed optional fields. Reported rate warnings include reset times when available. Recognized provider failures include recovery steps.
- See when history is shortened or omitted. Keep your place while replies stream and return to the latest output with **Ctrl+End**.
- Copy an original reply with `/copy` or choose a block with `/copy code`.
- Configure models and reasoning effort per provider. Agent panes handle supported commands locally and keep unknown slash commands in the editor.

## [0.8.0]

- Compose longer messages, find commands and Mods with `/`, preview multiple `@` files, and recall prompts with ↑ or **Ctrl+R**.
- Watch live activity, queue and reorder follow-ups, and review unsent work before changing providers or quitting.
- Open `/details` or **F5 → Provider details** for each provider's CLI settings and reported usage. Main Chat and side panes keep separate reports.
- Recover edited Mod fields when validation or pane placement fails. See local results and failed checks in Chat even when a filter hides every diagnostic.
- Save completed conversations on request with `/save-chat`. Use `/resume` with the same project and provider.

## [0.7.0]

- Ask Chat to run an installed Mod. Enable a specific version in **F9**, edit the proposed fields in **F6** and approve one run. Results stay local until shared.
- Keep the diagnostic and approved context across comparison follow-ups and retries. Edits after a handoff always wait for review, including in Auto edit.
- See stale reports in **F7** after external edits. **Ctrl+T** updates filtered checks. Changing form inputs refreshes a local template or marks an executable result stale.
- Inspect and repair a single provider binding in **F9** while other healthy providers and offline actions remain available.
- Keep action selection stable during a reload. A duplicate ID leaves the editor draft intact. Reopening a saved Mod checks both its path and revision.

## [0.6.0]

- Create a Mod in Chat, choose a menu and dock its form. The wizard remembers the parent folder. Start offline or ask an assistant to design a form. Edit with **Ctrl+E** and save with **Ctrl+S**.
- Generate provider bindings for recognized CLI plugins. **F9** shows discovery progress and recovery options. Executables require approval on each run. Invalid Mods and private add-ons are isolated.
- Read Markdown in Chat, comparison panes and Mod results, including responsive tables and code. Attachments and reviews keep the original text.
- After applying or undoing a source edit, see stale reports immediately. **Ctrl+T** checks whether the original diagnostic cleared, moved or remains.
- Preview the answer, question, diagnostic and optional source excerpt with **Ctrl+G**. **Ctrl+X** returns from a comparison to the previous workspace.

## [0.5.0]

- Press **Ctrl+K** to ask selected agents the same question about a diagnostic, source preview or tool result. Inspect recipients and context before sending.
- Use **Ctrl+G** in an agent pane to stage a completed answer in Chat. The label shows its source and destination. Edits proposed from that answer always wait for review.
- Keep pending changes and hunk selections through follow-ups. Confirm replacements. **Ctrl+Y** restores an interrupted draft and attachment without sending.
- Enable **Auto edit** for one session in F5. Older saved Auto edit preferences reset to Review. A saved Read only preference stays in effect on restart.
- Browse earlier reports in **F7** while a command runs. Return to the Live row or stay on your selected diagnostic through completion.

## [0.4.0]

- Follow tool output as it arrives. Press F7 to inspect the last five runs and request a rerun with fresh permission checks.
- Preview generated workspaces at the current terminal size, then apply, discard or undo. Panels can show timestamped file counts, tool availability and check, test or build outcomes.
- Select individual diff hunks in F6 and preview the resulting file. Use `/undo` to restore the last edit if the file is unchanged.
- Open F8 to run independent, read-only Codex, Claude Code and Ollama conversations alongside the primary Chat.

## [0.3.0]

- Drag a title to dock or swap panes. Keyboard users can choose a destination from Ctrl+P.
- Pin, search and compare source files with independent scroll positions.
- Open compiler diagnostics at their source location and attach individual messages to Chat.
- Edit multiline prompts with grapheme-aware cursor movement and visible paste limits.
- See the selected action and its availability even in a narrow terminal.

## [0.2.0]

- Drag horizontal and vertical dividers, including nested splits. See live sizes, release to keep the change or press Esc to cancel.
- Double-click a divider to balance its two sides within the available space.
- Keep saved layouts independent. Resizing a temporary preview or generated layout no longer overwrites a saved layout with the same name.
- Match click targets to the visible tabs, panes and dividers in compact terminals and when notices wrap.

## [0.1.0]

- Open a Ferro project in Chat, Project or Tools and arrange the panes with keyboard shortcuts.
- Install the supported public tools, inspect compiler diagnostics and attach tool output to a conversation.
- Choose Codex, Claude Code, local Ollama or offline mode. Review layout suggestions and single-file edits.
- Add private tools locally or from a GitHub commit with per-run approval.
