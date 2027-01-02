# Bundled tools

Run `ferro-tui setup` to install or verify the tools for this version of Ferro TUI. The first install downloads public GitHub archives without a GitHub account. The TUI checks its tool directory first, then your existing `PATH`. It leaves your shell configuration and other installations alone.

| Executable | macOS arm64 | Linux arm64 | Linux amd64 |
| --- | --- | --- | --- |
| `ferro` | 0.3.0 | 0.3.0 | 0.3.0 |
| `ferro-acp` | 0.1.0 | 0.1.0 | 0.1.0 |
| `ferro-capture` | 0.2.1 | 0.2.1 | 0.2.1 |
| `ferro-designer` | 0.1.0 | — | — |
| `ferro-desktop` | 0.201.0 | 0.201.0 | — |
| `ferro-harness-detect` | 0.1.0 | 0.1.0 | 0.1.0 |
| `ferro-memories` | 0.1.0 | 0.2.0 | 0.2.0 |
| `ferrodisk-mcp` | 0.4.0 | — | — |

Analyze layers, Audit components and Check contracts ask the [Ferro Architect](https://github.com/Helms-AI/ferro-architect) app on this computer over MCP. Setup does not install it.

A dash means setup has no compatible CLI to install. Setup reports those names separately. The bundle includes the Designer core alongside its matching CLI. ACP connects to an AI harness you install and authenticate separately.

## System requirements

- **macOS 15 or later on Apple Silicon.** On macOS 15 through 26, install the Xcode Command Line Tools first. Setup builds ACP and Harness Detection locally because their prebuilt binaries target macOS 27.
- **Linux with glibc.** Install Clang and Python 3.11 or later with SQLite support. Setup builds the same two Ferro tools locally and installs the Python CLIs for Capture and Memories. Desktop support on Linux arm64 is experimental.
- **All platforms.** Ferro uses Clang for build and test. Screen capture and desktop actions still require a graphical session, appropriate system permissions and platform utilities.

## Verification and offline use

The [tool catalog](../hosts/terminal/internal/bundle/catalog.go) pins each download URL, SHA-256 digest and list of files to extract. It uses the [Ferro compiler release](https://github.com/Helms-AI/ferro/releases/tag/v0.3.0), [Ferro Marketplace binaries](https://github.com/Helms-AI/ferro-marketplace/tree/ec08f1b2ed058d73a932fe23d0d35185e57749e9/plugins) and platform-specific releases or source revisions. Versions follow the available binaries for each platform. For example, the Marketplace ships Designer 0.1.0 even though newer source is available.

Setup verifies each archive before extraction and publishes the complete installation in one rename. Each set of pins has its own directory under `~/.local/share/ferro-tui/`. Running setup again checks the recorded file hashes offline. If a tool changed or is missing, move the affected tool directory aside and rerun setup. Network-backed actions still need their usual connections.
