# Limits

Sizes and situations that Ferro TUI doesn’t handle.

| What | Limit |
|---|---|
| Smallest window | 40 columns by 14 rows |
| Files found in a project | 2,000 `.ferro` files |
| File preview or attached file | 64 KiB |
| One message with its files | 1 MiB |
| Output kept for a run | 128 KiB for each stream |
| Runs kept | 5 |
| Messages waiting in the queue | 8 |
| File you can change through a review | 1 MiB |

- It works with `.ferro` files. Other files are not listed.
- It doesn’t run on Windows or on Intel Macs.
- It has no text editor for your source. Use your own editor beside it, or review an agent’s change.
- If tmux or your terminal uses a shortcut itself, find the action with **Ctrl+P**.
