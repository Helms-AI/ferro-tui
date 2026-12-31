# Run a Mod from Chat

**Project Checks** can filter the compiler report without sending the result to your agent.

1. [Create Project Checks](MODS.md) or load an existing Mod. In **F9 → Manage Project Checks → Enable in Chat**, review the catalog entry and press **y**. This choice applies to that version of the Mod.
2. Open **F2 Chat** and ask `Run the Project Checks Mod and show only errors containing "shipping".`
3. Look for **Suggested Mod · Project Checks → Check project**. Press **F6**. Verify the provider and action. Edit **Filter diagnostics** as needed. Use **Tab** or **↑ ↓** to move, **← →** to change a choice and **Space** to flip a toggle.
4. **Enter** shows the final values and the resolved command. **y** runs it once. **n** cancels that run. **Esc** leaves a review pending and **Ctrl+D** in the Mod review discards it. Even Auto edit requires approval.
5. Look for **Ferro · Local** in Chat. It shows the Mod, action and outcome. A local template includes a short preview. Executable output stays in the Mod and Output panes. These local entries stay out of agent prompts and disappear with their conversation history.

For a filtered check, **Failed · 0 of 2 diagnostics matched** means the compiler found two errors outside the filter. **F7** keeps the full report. Focus the Mod and use **Ctrl+G** to stage its filtered result or **Ctrl+K** to preview a comparison. Both include the outcome and match count even when nothing matched. [How stale results are handled](RESULTS.md).

For a local shortcut, `/mod project-checks` opens the pane. Offline use needs no Chat permission. The read-only conversation panes in **F8** cannot run Mods. To change the provider for main Chat, use **F5 → Agent**. Switching starts a new conversation.

## Correct a proposal

- **Invalid field.** F6 keeps your edits and focuses the field that needs correction. Text fields accept up to 2048 UTF-8 bytes. Shorten the input if the resulting argument or template would be too large. Press **Enter** to review again.
- **No room for a pane.** Press **Esc**, close an unneeded pane with **Ctrl+W**, then return with **F6**. Ferro checks room for the Mod and any required Output pane before asking for approval. A failed attempt leaves the current form unchanged.
- **Changed inputs.** If the pane changes while the agent is replying or during review, request a fresh proposal. When the provider repeats the same action against a new snapshot, confirm the replacement and review the new values before running it.

## What crosses the provider boundary

Only the primary Chat prompt includes the enabled Mod catalog. Ferro shares the Mod ID and name, command IDs and labels, and field IDs, labels, types and choices. Keep sensitive information out of these descriptions. The catalog omits paths, executable arguments, templates, defaults, current inputs and results. Text you type or attach is shared separately. A provider with project read access may independently read files in its workspace.

The catalog is limited to 64 KiB per prompt. Ferro skips entries that do not fit. If a Mod is missing, check the active provider in **F9**, disable unused Chat entries and ask again. **Disable in Chat** revokes access. A new manifest revision needs new consent. A modified provider binding can be repaired individually in **F9**.

## Proposal format

Codex, Claude Code and text providers such as Ollama receive the same contract. A reply may contain one operation. For Project Checks the block looks like this.

```ferro-mod
{"mod":"project-checks","command":"check","fields":{"filter":"shipping","failures":"true"}}
```

All field values are strings. Use `{}` to take the manifest defaults. Missing inputs use defaults even if the pane already contains other values. Ferro rejects extra properties, duplicate keys, unknown IDs and invalid choices. An executable or argument list cannot be supplied by the assistant. For a tool requiring an additional local path or search term, Ferro prompts you directly before final confirmation.

Ferro verifies the provider, Mod source, binding, command and inputs again before execution. A change can invalidate a proposal. Check the current form and ask for a new proposal. Executable Mods also require a matching SHA-256 digest. The existing [tool permissions](WORKSPACE.md) still apply.
