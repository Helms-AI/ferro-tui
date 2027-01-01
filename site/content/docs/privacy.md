# What stays on your computer

What Ferro TUI keeps, what it sends and what it asks first.

## What leaves your computer

Ferro TUI sends nothing by itself when you work. Your text goes out when you send a message to Codex or Claude Code, and then their rules apply. They can also read your project while they answer. Ollama runs on your own computer.

Before a message with files is sent, you see the recipient and the full text.

## What is kept

| What | Where | Until |
|---|---|---|
| Conversations | Memory | You quit |
| Conversations you save | Plain text in a private folder | You delete them |
| Results | Memory, the last five | You quit |
| Theme, layout and settings | Your settings folder | You change them |

## What it asks first

- Tests, because they run your project’s code
- Builds, because they write a file
- Private tools, every time
- Every source change, unless you turned on Auto edit

Only open projects, tools and agents you trust.
