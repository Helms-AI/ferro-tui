# Install

One line downloads Ferro TUI and its tools, and checks them before it installs them.

```sh
curl -fsSL https://github.com/Helms-AI/ferro-tui/releases/latest/download/install.sh | sh
```

Then open it in your project:

```sh
~/.local/bin/ferro-tui .
```

If `~/.local/bin` is on your `PATH`, `ferro-tui .` is enough.

## Which computers it runs on

| System | Tools you get |
|---|---|
| Mac with Apple silicon, macOS 15 or later | 9 |
| Linux on arm64 | 7 |
| Linux on amd64 | 6 |

There is no version for Windows or for Intel Macs. We tested the line above on a Mac. We have not run it on Linux.

## What you need first

- **Mac.** On macOS 15 to 26, install the Xcode Command Line Tools: `xcode-select --install`.
- **Linux.** Install Clang and Python 3.11 or later, with SQLite support. Your system must use glibc.
- **A terminal** of at least 40 columns by 14 rows.

You don’t need a GitHub account. You don’t need a coding agent either, but you can [connect one](agents).

## Read the script first

If you prefer to look before you run it, download it as a file:

```sh
curl -fsSL https://github.com/Helms-AI/ferro-tui/releases/latest/download/install.sh -o install-ferro-tui.sh
```

It is 33 lines long. It downloads one program, compares it with the published SHA-256 hash, and asks that program to set up the tools.

## Check the installation

```sh
~/.local/bin/ferro-tui doctor
```

`doctor` lists each tool, each coding agent it found, and where they are. It doesn’t check whether you are signed in to an agent.

## Where it puts things

| What | Where |
|---|---|
| The program | `~/.local/bin/ferro-tui` |
| The tools | `~/.local/share/ferro-tui/` |

Set `FERRO_TUI_BIN` before you run the script to put the program in another folder. Your shell settings are not changed.
