# From a compiler error to a verified edit

Run **Ctrl+T** from a workspace pane to check the project. Select an error in Output. **Ctrl+G** attaches its location and message directly to Chat. To compare suggestions first, use **Ctrl+K**.

## Compare and stage

1. Type a question. Use **Tab** or **Shift+Tab** to reach the checkboxes. **Space** or a click toggles a row. Idle agents and the selected diagnostic start checked. The source excerpt starts off.
2. Press **Enter** to review the recipients and complete request. **PgUp** and **PgDn** page through it. Press **n** to revise or **y** to send the same request to each selected agent. Each side conversation remains read only.
3. Focus a completed answer with **Tab**. **Ctrl+G** opens **Stage in Chat** for a response to a shared diagnostic. The heading identifies the reviewer and the destination. Use **↑** and **↓** to select a part, **Space** to include or remove it and **PgUp** or **PgDn** to inspect the attachment. The answer, original question and diagnostic start checked. Source requires a separate opt-in here, even if you shared it with the reviewers.
4. Press **Enter** to stage the selected text. Ferro asks before replacing another attachment. Your Chat draft stays intact. Type your instructions and press **Enter** to send to the primary agent. Press **Esc** to detach instead.

The excerpt captures up to two lines on either side of the diagnostic when you open **Ask agents**. If the source changes before you share the diagnostic, use **Ctrl+T** for a [fresh report](RESULTS.md). After approval, follow-ups and handoffs use the original snapshot. The option is available for scanned project sources with a valid location, a file up to 64 KiB and an excerpt up to 2 KiB. Missing files, links and unsafe control characters suppress the option. Review the text before sharing it. Each provider may also have its own access to the workspace.

A regular answer without a shared diagnostic stages directly. Incomplete replies cannot be staged. If a request fails or you interrupt it, use **Ctrl+Y** in the affected pane to restore the draft and the exact attachment. Press **Enter** when ready to retry.

## Follow up on a suggestion

Ask another question in a side pane to continue that comparison with just its reviewer. The shared diagnostic stays attached. The reviewer receives the original source excerpt again only if you included it in **Ctrl+K**. Press **Ctrl+G** after a follow-up to preview the latest answer with the original question and diagnostic. Select the source separately for Chat.

Chat keeps the parts you selected for later turns. A snapshot label above the composer shows what will go with your next message. Press **Esc** in an idle pane to detach its snapshot. Earlier replies stay in that conversation and can still inform the next answer. Ordinary source files and tool output go with one request.

Start another comparison with **Ctrl+K** to ask a separate question. The selected reviewers can still display older messages, but Ferro excludes them from the new request and its follow-ups. Use `/new` to clear the focused conversation. Switching the primary agent also resets Chat.

## Review, check and undo

Use **F6** to inspect the proposed diff. Use **←** and **→** to move between hunks, **Space** to include or exclude one and **p** to preview the result. Press **Enter** and approve the selected edit with **y**. Once Chat receives a staged answer or review context, every proposed edit in that conversation requires review, even under **Auto edit**. This still applies after a follow-up, retry or detach. Start a new Chat with `/new` to return to your normal edit policy.

After a successful edit or undo, prior Check, Test and Build reports immediately show **Stale** in the dashboard, Output and **F7**. Their original times and contents stay available. Press **Ctrl+T** to run Check. Each action refreshes only its own result. Test, Build and other operations that run code or write files still require approval.

| Check result | How to read it |
| --- | --- |
| Original error remains | Same project path, message, line and column. |
| Original error moved | A single match for that file and message at a different location. |
| Original error cleared | The compiler returned a successful structured check with no diagnostics. |
| Could not match the original error | The report was unavailable, incomplete or ambiguous, or different errors remain. Inspect Output. |

Use **Ctrl+P → Undo last source edit** or type `/undo` in Chat and confirm. Run **Ctrl+T** again to compare with the same original diagnostic. **F7** retains the last five reports for this session.

## Return to the workspace

Press **Ctrl+X** or choose **Back to workspace** from **F8** or **Ctrl+P**. The original split tree, focus, zoom, pane scroll positions and diagnostic selection return. A report from before an edit carries its stale marker. Newer results stay in **F7**. Return to either conversation through **F8**. Repeated comparisons keep one return point until you use it. **Undo generated layout** has its own independent restore point.
