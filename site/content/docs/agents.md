# Connect an agent

Ferro TUI uses the coding agents that are already on your computer.

It looks for Codex, Claude Code and Ollama. Press **F5** and choose **Agent**.

| Agent | What you need | What it can see |
|---|---|---|
| Codex | The `codex` command, signed in | Your project, read only |
| Claude Code | The `claude` command, signed in | Your project, read only |
| Ollama | A local model, named in `FERRO_TUI_OLLAMA_MODEL` | Only the text you send |
| Offline | Nothing | Nothing. The tools still work |

Sign in with the agent’s own command first. Ferro TUI doesn’t handle your sign-in.

## Ask about an error

1. Select the error and press **Ctrl+G**. It is now attached to your message.
2. Type your question and press Enter.

## Ask several agents

1. Select an error and press **Ctrl+K**.
2. Type the question. Press Space to leave out an agent.
3. Press Enter to see exactly what will be sent and to whom, then **y** to send.

Each agent gets the same request and none of your earlier messages. When you like an answer, press **Ctrl+G** in its pane to bring it to Chat.

## Separate conversations

**F8** opens an agent in its own pane, with its own history. These panes are read only. Only the main Chat can propose a change.
