# Tools that come with it

Ferro TUI installs a matching set of Ferro tools and keeps them separate from your own.

| Tool | Mac | Linux arm64 | Linux amd64 |
|---|---|---|---|
| `ferro` | 0.3.0 | 0.3.0 | 0.3.0 |
| `ferro-acp` | 0.1.0 | 0.1.0 | 0.1.0 |
| `ferro-architect` | 0.5.0 | 0.5.0 | 0.5.0 |
| `ferro-capture` | 0.2.1 | 0.2.1 | 0.2.1 |
| `ferro-designer` | 0.1.0 | none | none |
| `ferro-desktop` | 0.201.0 | 0.201.0 | none |
| `ferro-harness-detect` | 0.1.0 | 0.1.0 | 0.1.0 |
| `ferro-memories` | 0.1.0 | 0.2.0 | 0.2.0 |
| `ferrodisk-mcp` | 0.4.0 | none | none |

These are the versions in Ferro TUI 0.11.0. Newer versions of some tools exist on their own. Desktop support on Linux is experimental.

## What you can run

| Action | Tool |
|---|---|
| Check project, Run tests, Build project, Compiler version | `ferro` |
| Analyze layers, Audit components, Check contracts | `ferro-architect` |
| Memory briefing, Search memories | `ferro-memories` |
| Discover agents | `ferro-harness-detect` |
| List ACP agents, Test ACP offline | `ferro-acp` |
| Check contrast, Inspect design system | `ferro-designer` |
| Desktop permissions | `ferro-desktop` |
| Capture status, Read image text | `ferro-capture` |
| Project disk usage | `ferrodisk-mcp` |

## Check or repair them

```sh
ferro-tui setup
```

This compares each tool with its recorded hash, without using the network. If one is damaged, move its folder out of `~/.local/share/ferro-tui/` and run the command again.

## From the shell

| Command | What it does |
|---|---|
| `ferro-tui .` | Open this project |
| `ferro-tui setup` | Install or check the tools |
| `ferro-tui doctor --json` | Show what was found, for a script to read |
| `ferro-tui actions --json` | List every built-in action |
| `ferro-tui addon list` | List your private tools |
| `ferro-tui --version` | Show the version |
