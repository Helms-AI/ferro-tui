# Ferro TUI

Inspect a Ferro project, run the compiler and ask a coding assistant about the result without leaving the terminal. Pick a starting view, arrange the panes and save the layout for next time.

![Project view with Ferro source and a docked conversation](docs/project.png)

## Install

On Apple Silicon or Linux arm64 and amd64, download and run the [installer](install.sh).

```sh
curl -fsSL https://github.com/Helms-AI/ferro-tui/releases/download/v0.11.0/install.sh -o install-ferro-tui.sh
sh install-ferro-tui.sh
~/.local/bin/ferro-tui doctor
~/.local/bin/ferro-tui .
```

The installer verifies the host binary and installs the supported public tools. Apple Silicon gets nine tools, Linux arm64 gets seven and Linux amd64 gets six. Linux requires Clang and Python 3.11 or later. macOS 15 through 26 requires the Xcode Command Line Tools. See [versions and prerequisites](docs/TOOLS.md).

The TUI uses the agent CLIs you already have. The first launch offers Codex first when available, then Claude Code and a locally configured Ollama. Pick **Offline** to work without a model. Change your choice in **F5 Settings**. The app remembers the selection and leaves your shell and agent configuration alone.

## Move Chat

With another pane visible, type “Move Chat to the right”. The docking preview highlights a target. Press Tab to choose another pane, Enter to place Chat, or Esc to keep the request for editing. You can also ask for left, top or bottom. This uses the same local layout controls as keyboard docking.

Ask “Undo the last Chat move” to restore the previous split and focus. This works once in the same layout. It keeps edits made inside panes after the move. If you resize or reopen the layout, Ferro leaves it alone and keeps your request in the composer.

## Save a workspace layout

Ask “Save this workspace as Engineering Review” in Chat. Edit the suggested name and press Enter. Replacing an existing layout requires confirmation. Press Esc to keep the request in Chat. Names accept up to 40 characters, including single spaces between words.

This saves the current pane arrangement in local settings. Chats, attachments and temporary form answers stay out of the layout. Ask “Show my layouts” or type `/load` to search. Press Enter to open the selected layout or Esc to return to the draft. To open one directly, ask “Open saved layout Engineering Review” or type `/load Engineering Review`. Use `/layout` with a description to request a new design from your provider.

After you apply a generated layout or edit an unnamed view, F2–F4 and the command palette ask before discarding the arrangement. Press Esc to keep it, then use Ctrl+P → Save layout as. You can leave an untouched temporary view directly.

## Try it in a trusted project

1. Open **F3 Project**. Move through the Ferro files with the arrow keys. Press **Enter** to focus the source or **Ctrl+G** to attach the file preview to a message.
2. Open **F4 Tools** and run **Check project**. Click an error to open its location. Select an error and press **Ctrl+K** to ask several agents. Press **Enter** to check the recipients and request, then **y** to send. In the pane you prefer, press **Ctrl+G** to preview its answer, question, diagnostic and optional source excerpt. Press **Enter** to stage the selection in Chat. Ask Chat to propose a fix.
3. Open **F6 Review** to inspect a proposed change. Press **Enter** then **y** to accept, or **d** to discard. Press **Ctrl+T** to recheck the original diagnostic. **Ctrl+X** returns to the previous workspace.
4. In **F2 Chat**, try `/layout put chat on the left and a panel with check, test and contrast actions on the right`. Review the proposed panes before applying them. **Ctrl+P → Save layout as** keeps the arrangement. Choose it in **F5 → Startup view**.

![Toolbox with a passing project check](docs/tools.png)

## Create a Mod

For a [live dashboard](docs/MOD-DASHBOARDS.md), try `Build me a project dashboard with build status, the latest test result and a button to run tests. Put it under Development.` Ask for tabs, tables or side-by-side metrics, then press **Ctrl+S** to review and save.

Try `Build a Mod for release notes with a title and a Ready toggle` in Chat. Review the request, press **Enter** to send it, then use **Tab** to try the form. Switch back and ask for changes such as `Add a notes field`. Type `Keep it under Quality` to review and save. See [the conversational builder](docs/MOD-DESIGN.md) for controls and sharing details.

Type `Create a mod called Project Checks. Put it in a new Quality menu.` in Chat. Choose a template, folder and menu position. Ferro remembers the parent folder for future Mods. The new form opens in a dockable pane. Edit it with **Ctrl+E**, save with **Ctrl+S** and watch it reload.

To [run a Mod from Chat](docs/CHAT-MODS.md), choose **F9 → Manage Project Checks → Enable in Chat**. Ask `Run the Project Checks Mod and show only errors containing "shipping".` Press **F6** to edit the filter, **Enter** to see the command and **y** to run once. Sharing results is a separate choice.

Choose **Design with** your active agent to generate a custom form, or start from an offline template. [The Mod guide](docs/MODS.md) covers menus, custom panes, loading folders and automatic bindings for compatible CLI plugins.

## Controls

| Control | Action |
| --- | --- |
| F1 · Ctrl+P | Show shortcuts · find actions, tools and layouts |
| F2 · F3 · F4 | Open Chat · Project · Tools |
| F5 · F6 | Settings · review the pending proposal |
| F7 · F8 | Recent runs and live output · independent agent panes |
| F9 · F10–F12 | Manage Mods and inspect activity · open custom menus |
| Ctrl+E · Ctrl+S in Mods | Edit the manifest · validate, save and reload |
| Ctrl+T · Ctrl+X | Recheck the project · return from comparison |
| Ctrl+K | Choose agents, edit one question and preview the shared context |
| / · @ in Chat | Find commands and Mods · attach project files |
| Ctrl+S · Alt+↑ or Alt+↓ in Chat | Search questions and replies · jump by exchange |
| Ctrl+Z · Alt+Y in Chat | Undo or redo a draft edit |
| @file.ferro:5-12 · /open | Review selected lines to send · preview a cited location |
| Ctrl+R · Ctrl+Y in Chat | Search prompts · restore an interrupted request or edit the next follow-up |
| /details | Browse turns with [ and ]. Press d for all fields |
| /queue list | Manage follow-ups. Press p to pause or resume and s to review sending one now |
| /model · /effort | Change the current provider's settings |
| /copy · /copy code | Copy a reply · choose a code block |
| Ctrl+End | Jump to the latest output without stopping a reply |
| /save-chat · /resume | Save or resume a local conversation |
| ← and → · Space · p in diff review | Select a hunk · include or exclude · preview the result |
| Tab · Shift+Tab | Focus the next or previous pane, including panes hidden at narrow widths |
| Ctrl+B · Ctrl+J | Split side by side · stack vertically |
| Ctrl+O · Ctrl+P → Move pane forward | Change the pane type · swap with the next pane |
| Drag a pane title | Drop on an edge to dock, or in the center to swap |
| p · o · s in Source | Pin or unpin · open a file · open another file beside it |
| / · n · N in Source | Find text · next matching line · previous matching line |
| Ctrl+N or Alt+Enter | Insert a newline in Chat. Enter sends |
| Drag a divider | Resize either side live. Release to save in a named layout or press Esc to cancel |
| Double-click a divider | Balance the two sides within their minimum sizes |
| Alt + or − | Adjust the nearest divider by five percentage points |
| Ctrl+W · Ctrl+F | Close the pane · toggle full size |
| Ctrl+L · Ctrl+G | Refresh files and tools · attach a file, diagnostic, result or completed agent reply |
| Esc · Ctrl+C | Back or stop work · cancel a task or quit when idle |

Use **Ctrl+P** for layout actions if a terminal multiplexer intercepts a shortcut. The terminal must be at least 40 columns by 14 rows. **F5 → Theme** cycles through the built-ins and the [shared Ferro theme](docs/WORKSPACE.md#preview-a-theme). Type **Show themes** to preview installed themes. Terminals that set `NO_COLOR` request monochrome output.

## Agents and permissions

Use **F5 → Provider details** or `/details` to inspect a CLI and its reported model, token usage, costs, tools and limits where available. Browse with ← and → without switching agents. Compare the requested and reported settings for a turn. Press **d** for provider-specific diagnostics. See [Chat and provider details](docs/CHAT.md).

- **Read only** disables assistant edits. **Review** lets you choose hunks and preview the result. **Auto edit** requires confirmation each session. On restart, the saved Review or Read only policy returns. Older saved Auto edit settings reset to Review. An edit proposed from a staged agent answer always waits for review. Each edit can modify one existing, writable, non-hidden `.ferro` file. In Chat, `/undo` offers one restore point in the current session and refuses to overwrite later changes.
- **F8 Agents** opens installed providers in separate read-only conversations. Each gets its own draft and history. Only the main Chat can propose actions, layouts or edits for approval. See [agent panes and review controls](docs/WORKSPACE.md#agent-panes).
- The adapters invoke Codex in a read-only sandbox and Claude Code in restricted plan mode. Authenticate in your agent CLI separately. For Ollama, install a local model and set `FERRO_TUI_OLLAMA_MODEL` to its name. Ollama receives the prompt and attached context, with no filesystem tools.
- Agents can read project data according to their own permissions and may send it to their providers. The TUI keeps conversation history in memory unless you confirm a local plain-text save with `/save-chat`. A direct source or tool attachment goes into the next prompt. A shared diagnostic stays with its comparison. A staged agent answer stays with Chat follow-ups. Esc detaches the snapshot. Follow-up edits still require review. The provider may retain its own records. Switch agents or use `/new` to clear the local conversation.
- Tests execute project code. Builds write `ferro-app`. Both require confirmation. Private tools also require approval every time, including in Auto edit. Only use trusted projects, tools and agent installations.

## Further reading

- [Run a Mod from Chat](docs/CHAT-MODS.md)
- [Check and share results](docs/RESULTS.md)
- [Mods and provider bindings](docs/MODS-FORMAT.md)
- [Markdown in the terminal](docs/MARKDOWN.md)
- [Compare, hand off and verify a fix](docs/VERIFICATION.md)
- [Workspace, commands and generated panels](docs/WORKSPACE.md)
- [Public tools and platform matrix](docs/TOOLS.md)
- [Private tools and GitHub registry](docs/ADDONS.md)
- [Architecture, source build and roadmap](docs/PLAN.md)
- [Component roadmap](docs/COMPONENTS.md)

Ferro TUI is [MIT licensed](LICENSE). Installed tools retain their own licenses.
