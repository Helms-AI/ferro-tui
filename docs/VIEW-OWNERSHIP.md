# Terminal view ownership

This map describes revision `1e468f8`. Source paths below are relative to [the terminal studio](../hosts/terminal/internal/studio/). At this revision one `workspace` owns the session. The owners below describe which code should change each part of that shared state as views move behind a registry.

## View and pane identity

A **view** is a named layout. The embedded [workspace.json](../hosts/terminal/internal/hostspec/workspace.json) declares three defaults. A **pane** is a leaf in the layout tree. Its lowercase identifier selects behavior. Multiple leaves can use the same identifier.

| View | Default panes in layout order |
| --- | --- |
| `Chat` | `chat`, `status` |
| `Project` | `files`, `source`, `chat` |
| `Tools` | `tools`, `status`, `output` |

In [layout.go](../hosts/terminal/internal/studio/layout.go), `review` is also a standard pane. Three specialized leaves carry additional identity or content. A `mod` stores its Mod ID, an `agent` stores `codex`, `claude` or `ollama`, and a `panel` stores its title and rows. Dashboard bindings belong to panel rows. Settings, menus and Build Mod are overlays. Keep their labels separate from pane IDs.

## Shared state and dependencies

| Owner | Workspace fields | Boundary to preserve |
| --- | --- | --- |
| Shell and layout | `layout`, `name`, `focus`, `frame`, `pointer`, `zoom`, `priorLayout`, `menu`, `choice`, `scroll` | The shell owns geometry, focus, global shortcuts, docking and overlay routing. A leaf owns its local reading position. |
| Project and source | `files`, `file`, `source`, `links`, `edits` | File selection feeds unpinned source panes. Pinned text, search and location follow their leaf. Diagnostics and citations request navigation. |
| Tools, output and status | `commands`, `tool`, `ready`, `scanned`, `runs`, `diagnostics`, `output`, `resultName` | The runner executes commands. Dashboard rows observe only file count, tool readiness and public check, build and test outcomes through `dashboard.go`. |
| Chat and agent panes | `history`, `live`, `draft`, `attachment`, `chat`, `agents`, `parallel` | The main conversation owns submissions. Comparison panes have separate streams. A selected excerpt can be staged for Chat without sending it. |
| Review and execution | `proposal`, `approval`, `question`, `confirm`, `busy`, `cancel`, `updates` | The host owns confirmation and cancellation. Showing a proposal or restoring a view cannot execute it. |
| Mods | `mods.registry`, `mods.entries`, `mods.forms`, `mods.builder`, `mods.wizard`, `mods.edit` | Installed forms are keyed by Mod ID. Builder history and preview stay separate until Keep. The Mod catalog owns validation, registration and revision checks. |

## Routing and restoration

- [terminal.go](../hosts/terminal/internal/studio/terminal.go) serializes terminal events, run updates, agent streams, discovery and design replies. Background work returns events to this loop. Keep rendering free of provider calls, scans and process launches.
- `page.go` paints the frame and handles mouse input. `panes.go` draws tiles. `keyboard.go` routes global and overlay keys before focused pane behavior. Preserve the same pane identity across drawing, pointer hit testing and keyboard handling.
- [workspace.go](../hosts/terminal/internal/studio/workspace.go) opens named layouts by cloning their trees. `show` first focuses a matching leaf, then tries its default view where applicable. A temporary unnamed layout requires an explicit save.
- `settings.go` stores named layouts, startup view, theme, provider preferences and Mod directory in `settings.json`. Session approval for Auto edit is excluded. The private `node.state` in `source.go` follows a moved leaf but is omitted from JSON. Saved conversations use `chat_saved.go` separately.
- Preserve the distinction between saved layouts and proposed layouts. `node.validate` accepts valid Mod and agent references on disk. `decodeLayout` rejects them in proposed layouts and directs users to F9 and F8. Keep depth, leaf count, action and binding validation at this boundary.

A registered view should receive only the state it displays and the actions it may request. Keep terminal access, provider selection, command resolution, permissions and persistence with their existing owners. Registering a view must not grant access to the entire workspace.
