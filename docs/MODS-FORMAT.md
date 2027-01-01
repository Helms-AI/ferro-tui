# Building a Ferro Mod

A Mod is a UTF-8 JSON file. Ferro owns the menu item, pane, form, command dispatch and Markdown display. A Mod can work offline, in a Codex workspace and in a Claude Code workspace without separate source files.

## Check a Mod before loading it

Run these commands from a terminal or an agent workflow. They do not start the interactive workspace, install a Mod, contact a provider or run a command from the manifest.

```sh
ferro-tui mod capabilities
ferro-tui mod capabilities --json
ferro-tui mod pack-capabilities --json
ferro-tui mod check-pack docs/examples/team-dashboards.json --json
ferro-tui mod check ./release-note/mod.json
ferro-tui mod check ./candidate.json --json
```

**Capabilities** lists the active host’s dashboard vocabulary, navigation destinations, schema version and layout limits. **Pack capabilities** reports the supported template pack version, dashboard schema, size limit, legacy array support and default export format. **Check** validates one local file against the form or dashboard schema. It accepts a candidate file before you rename it to `mod.json`. The file must be a regular file no larger than 16 KiB. Use a path such as `./-candidate.json` for names starting with a dash.

The JSON `references` array pairs a component with its accepted ID prefix and target schema. For example, `navigate` accepts `workflow:` for render-only forms and `dashboard:` for saved dashboards. The `metrics` component accepts only `dashboard:` and reads one hop. A dashboard can contain four metric references, each showing up to three distinct metrics. Discovery never enumerates installed IDs.

**Check-pack** validates every dashboard in a versioned template pack or a legacy array. It reports the number of templates only when all of them pass. An invalid file returns a nonzero status and a safe diagnostic. The JSON report includes `valid`, `templates` and, on failure, `issue`.

A valid manifest returns exit status zero. Invalid or unreadable input returns nonzero. With `--json`, read the report on standard output and inspect `valid` and `issue`. The report omits the file contents and location. A successful check covers static structure only. Loading, program verification, provider support and execution approvals are separate checks.

## Try a working Mod

In Chat, enter `/mod new` or ask Ferro to “create a mod called Release Note”. The wizard creates `<chosen directory>/<id>/mod.json` and registers it. **Ctrl+E** opens the source from the Mod pane. Replace it with this example and press **Ctrl+S**. Alternatively, save the example as `release-note/mod.json` and choose **F9 → Load from folder**.

```json
{
  "schema_version": 1,
  "id": "release-note",
  "name": "Release Note",
  "menu": "Quality",
  "title": "Release summary",
  "submit": "Preview note",
  "fields": [
    {"id": "topic", "label": "Change", "kind": "text", "default": "Mod editor"},
    {"id": "status", "label": "Status", "kind": "select", "options": ["Draft", "Ready"]},
    {"id": "tested", "label": "Tests passed", "kind": "toggle", "default": "false"}
  ],
  "commands": [
    {"id": "preview", "label": "Preview", "action": "render"}
  ],
  "template": "## {topic}\n\n**Status** {status}\n\nTests passed · {tested}"
}
```

Open **Quality → Release Note**. Use ↑ and ↓ to move between controls, ← and → to change a choice, and Enter to run the selected command. Enter on a field runs the current command, initially the first. Reordering commands keeps that selection. If the command disappears or changes what it runs, use ↑ or ↓ to choose an action again. Change `submit` to `Review note` and save. The open pane picks up the new label. Keep field IDs and kinds stable to retain compatible form values.

## Run a Mod from Chat

Choose **F9 → Manage Release Note → Enable in Chat**. Read the list of names, IDs, command labels, field labels, types and choices that Ferro can send to the selected Chat provider. Press **y** to enable that version. Keep sensitive information out of those labels and choices. The description omits the source path, executable, arguments, template, defaults and current form values.

1. In Chat, ask “Run Release Note for the new Mod wizard and set the status to Ready.”
2. Open **F6** to check the proposed command and edit the inputs. **Tab** moves between fields. Use **←** or **→** to change a choice.
3. Press **Enter** for the final preview. Check the inputs and any program and arguments. Press **y** to approve one run or **n** to cancel. **Ctrl+D** discards a proposal from the review screen. Results stay local until you choose to share them.

The agent proposes a registered Mod ID, command ID and string values for declared fields. Ferro resolves the action locally and fills omitted fields from the manifest defaults. Side-by-side reviewers remain read-only.

The setting applies across Chat providers for that exact source, ID and location. Changes to the manifest require a new opt-in for the updated version. Choose **Disable in Chat** to revoke access while keeping the local pane and menus. Disabling or unregistering the Mod also clears its Chat permission.

## Manifest version 1

Use one JSON object up to 16 KiB. Unknown properties and duplicate keys fail validation. IDs begin with a lowercase ASCII letter and contain up to 48 lowercase letters, digits, hyphens or underscores. Give each Mod a unique ID. Field IDs and command IDs must each be unique within their respective lists.

| Property | Purpose |
| --- | --- |
| `schema_version`, `id`, `name`, `menu` | Required. Use numeric version `1`, a stable ID, a display name and an existing or new menu name. |
| `before` or `after` | Optional placement relative to an exact displayed item label. For example, use `"menu": "Settings", "before": "Agent"`. Omit both to append. |
| `title`, `submit` | Optional pane title and single-command button caption. With multiple commands each uses its own label. |
| `fields` | Up to 12 labeled inputs. Each has `id`, `label`, `kind` and an optional string `default`. |
| `commands` | Required. Provide 1–12 objects with `id`, `label` and `action`. Only `exec` accepts `program`, `args` and `sha256`. |
| `template` | Markdown for `render`, up to 8 KiB. The expanded result must fit in 128 KiB. |

Names, captions and labels are single-line strings up to 80 bytes. A `text` field accepts a single line up to 2,048 bytes. A `select` field requires 1–64 distinct, nonempty string `options` and defaults to the first. A `toggle` takes the strings `"true"` or `"false"` and defaults to `"false"`. Avoid secrets in manifests and arguments.

### Actions

- `render` fills the template with the current form values and displays Markdown. A token such as `{topic}` must match a declared field. Substitution happens once, so a value containing `{status}` remains literal.
- Use a built-in action ID to keep the host's existing arguments and permission checks. Available IDs are `check`, `test`, `build`, `version`, `analyze`, `audit`, `governance`, `brief`, `recall`, `agents`, `ready`, `transport`, `contrast`, `design`, `desktop`, `capture`, `ocr` and `usage`. For a two-command form, try `[{"id":"check","label":"Check project","action":"check"},{"id":"test","label":"Run tests","action":"test"}]`.
- `exec` requests permission to run a separate local executable. Use a clean relative `program` path under the Mod directory, for example `bin/report`. Supply its lowercase SHA-256 hex digest in `sha256`. Compute it with `shasum -a 256 bin/report` on macOS or `sha256sum bin/report` on Linux. Use a regular executable file up to 64 MiB without symlinks. Each string in `args` remains one argument, including after `{field}` substitution. The host does no shell expansion. The limit is 64 arguments of 2,048 bytes each, up to 8,192 bytes each after expansion.

**Only approve executables you trust.** A digest verifies the file contents. An approved program can use your account's access to files, the environment and the network. Inspect the resolved command and arguments on each run. Changing the executable requires a new digest.

## Discovery and recovery

**Load from folder** remembers one canonical location. **Add directory** watches a collection for `mod.json` directly in that folder and one level below it. A collection can also hold CLI companions directly in the watched folder. Opening an arbitrary project does not register its Mods.

Ferro stores paths, watched directories, disabled entries, Chat permissions and exclusions in `$XDG_CONFIG_HOME/ferro-tui/mods.json`, falling back to `~/.config/ferro-tui/mods.json`. **Disable** keeps the entry for later. **Unregister** excludes that file from automatic discovery and leaves the source intact. Load it explicitly to register it again. Stopping a directory watch leaves separate registrations in place.

External edits reload on the next scan, including saves that replace a file by renaming it. A broken revision pauses that Mod and retains its last valid layout when available. Fix it in the editor or choose **Restore previous version** when offered. Ferro remembers one previous valid source in the current session. A save or restore checks for newer changes and refuses to replace a changed file, a link or a read-only source. Create, save and restore check for ID conflicts before writing. If another registration already owns that ID, choose a unique ID in your draft. An external edit that duplicates an ID pauses the conflicting entry.

## Connecting a CLI plugin

Ferro looks for companion files beside installed executables in absolute directories on its process `PATH` and in watched directories. Installing a new executable in an existing directory is enough for the next scan. If you added a new directory to a different shell's `PATH`, use **Add directory** in the running TUI.

- `demo.ferro-mod.json` uses the full Mod format. Its `exec` commands may run only the adjacent `demo` executable.
- `demo.plugin.json` uses a single-command format. `id` must equal the executable's filename. `program` must be that filename or its exact canonical absolute path. Ferro creates a **Tools** item with a `run` command and fixed arguments. For example, replace the sample digest below with the digest of your executable.

```json
{
  "schema_version": 1,
  "id": "demo",
  "label": "Project report",
  "detail": "Summarize the current project",
  "program": "demo",
  "args": ["report", "--summary"],
  "sha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
}
```

Discovery reads metadata and verifies declared executable digests without launching the CLI. Ferro treats both companion formats as read-only. For an unsupported plugin format, supply one of these companion files after reviewing the CLI's documented interface. The existing [private tool installer](ADDONS.md) remains independent.

### What each provider loads

Ferro generates a versioned JSON binding for every loaded provider under `ferro-tui/mod-bindings/<mod-id>/<source-sha256>/<provider>.json` in your configuration directory. Each binding records the source fingerprint, provider, route, typed inputs, command IDs, actions and expected output kinds. Ferro checks the file before activating a mapping and again on invocation. Unchanged bindings are reused. A broken binding pauses only its provider. Other providers and the offline pane remain usable. A broken manifest or failed executable digest check pauses the Mod everywhere.

**F9 → Mod activity** names the affected provider. Press **d** to inspect paths and errors. For example, if the Claude Code file has changed, choose **F9 → Manage Release Note → Repair Claude Code**. Confirm with **y** to replace only the modified file. Ferro refuses to overwrite edits made after the review opened. For an unreadable file, fix access or move the file aside and choose **Retry Claude Code**. A missing binding is regenerated automatically.

The **Ferro** route keeps dispatch and approval in the TUI. This works with restricted Codex and Claude Code sessions and text-only providers. Discovery leaves provider settings and third-party plugin files intact. These bindings do not install native tools into an agent's own process or permit background execution.
