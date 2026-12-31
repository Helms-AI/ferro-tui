# Private tools

A private tool adds one command to the Ferro TUI tool list for your user account. Its executable, arguments and description stay in your local configuration. Projects cannot register tools through a file in the workspace.

Only install code you have reviewed. **Approving a run gives the executable your user account's access** to the current workspace, files, inherited environment and network. A tool can change or delete data. The digest checks that the executable matches the manifest you chose. It does not establish who wrote it or whether it is safe.

## Install from GitHub

Use a repository on `github.com` that you can read with the GitHub CLI. For a private repository, authenticate `gh` beforehand. Ferro TUI invokes `gh api --hostname github.com` for two files at a single commit. A GitHub Enterprise Server hostname, a custom API host and a `GH_HOST` override are unsupported. For those deployments, use the local setup below.

1. Commit the standalone executable for each supported platform, for example `dist/demo-mac` and `dist/demo-linux`. Use the actual binary bytes, without an archive or a Git LFS pointer.
2. Compute the SHA-256 of each file. Use `shasum -a 256 dist/demo-mac` on macOS or `sha256sum dist/demo-linux` on Linux.
3. Commit a manifest at `ferro-tui/demo.json` in the same repository. Replace the example digests with the lowercase hex values from step 2.

```json
{
  "schema_version": 1,
  "id": "demo",
  "label": "Project report",
  "detail": "Read the project's local report.",
  "args": ["report", "--summary"],
  "artifacts": {
    "darwin-arm64": {
      "path": "dist/demo-mac",
      "sha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
    },
    "linux-amd64": {
      "path": "dist/demo-linux",
      "sha256": "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"
    }
  }
}
```

4. Choose a reviewed commit that contains both files. Use the full 40-character lowercase Git commit ID. In a checkout of the tool repository, `git rev-parse HEAD` shows the current commit. Replace `OWNER/REPO` and the example commit below with your values.

```sh
ferro-tui addon install OWNER/REPO@0123456789abcdef0123456789abcdef01234567 demo
ferro-tui addon list
```

The installer selects the current platform by Go's operating system and architecture names, such as `darwin-arm64`, `linux-amd64` or `linux-arm64`. Omit entries for unsupported platforms. Each artifact path is relative to the repository root. Each path component must start with an ASCII letter or digit and contain only letters, digits, periods, underscores or hyphens. The path limit is 512 bytes.

Installation checks the digest and writes a local manifest and executable. **Installation never runs the tool.** It refuses to overwrite an existing manifest or binary. To try another version alongside an existing installation, give it a separate ID and matching manifest filename.

## Install from local files

Ferro TUI uses `$XDG_CONFIG_HOME/ferro-tui` when set, otherwise `~/.config/ferro-tui`. Use a user-owned configuration directory. Keep all private manifests and executables out of shared project directories.

The commands below assume a reviewed standalone file named `demo` is in the current directory. First check `ferro-tui addon list` for existing tools. The copy uses `-n` to preserve an existing file.

```sh
config="${XDG_CONFIG_HOME:-$HOME/.config}/ferro-tui"
umask 077
mkdir -p "$config/addons/bin"
cp -n ./demo "$config/addons/bin/demo"
chmod 700 "$config/addons/bin/demo"
printf '%s\n' "$config/addons/bin/demo"
```

Compute the installed file's digest with `shasum -a 256 "$config/addons/bin/demo"` or `sha256sum "$config/addons/bin/demo"`. Create `$config/addons/demo.json` with the following structure. Replace `program` with the absolute path printed above and `sha256` with the file's actual digest. JSON does not expand `~`, `$HOME` or other variables.

```json
{
  "schema_version": 1,
  "id": "demo",
  "label": "Project report",
  "detail": "Read the project's local report.",
  "args": ["report", "--summary"],
  "program": "/absolute/path/to/ferro-tui/addons/bin/demo",
  "sha256": "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
}
```

```sh
chmod 600 "$config/addons/demo.json"
ferro-tui addon list
```

## Validation and execution

- The ID must match the filename without `.json`. Use 1–48 lowercase letters, digits or hyphens, starting with a letter. The command ID in Ferro TUI is `private.demo`.
- Each manifest may contain up to 64 KiB of UTF-8 JSON. Unknown fields are rejected. Supply a nonempty label up to 80 bytes, detail up to 256 bytes and at most 64 literal arguments of up to 2,048 bytes each. Control characters and bidirectional formatting controls are rejected. Keep credentials out of labels, arguments and manifests.
- The executable must be a nonempty regular file of at most 64 MiB. Use mode `0700` for `addons`, `addons/bin` and the executable, and `0600` for its manifest. The configuration directory cannot be writable by other users. Symlinks at these locations are rejected. The program path must exactly match `<config>/addons/bin/<id>`.
- At load time Ferro TUI validates all private manifests, ownership, permissions, executable paths and hashes. The launcher reports invalid entries and keeps valid tools available. Correct the reported issue and run `ferro-tui addon list` again.
- Open the tools view and select the private action. Review the executable and arguments each time. Upon approval, Ferro TUI copies the executable to a file in the system temporary directory, checks that copy against the loaded digest and runs it in the current workspace with literal arguments. The temporary filename can differ on every run. Standard input is closed. No shell interpolation or interactive prompt is provided.
- The runner applies a two-minute timeout and limits output. It strips terminal control sequences and masks common credential patterns. A tool can still print sensitive information. Inspect results before sharing them or using them as model context.
