# Use Chat

Ask questions, attach files and run commands in one place. Press F2.

## Attach files

Type `@` and part of a file name, then Tab:

```text
Compare @cart.ferro and @main.ferro
```

Add lines to send only an excerpt:

```text
What does @cart.ferro:13-16 return?
```

Before anything is sent, you see who gets it and the full text. Press **y** to send.

## Commands

| Command | What it does |
|---|---|
| `/check`, `/test`, `/build` | Run the compiler |
| `/source`, `/output` | Attach the open file or the latest result |
| `/find` | Search the conversation |
| `/open src/cart.ferro:13` | Show that line |
| `/model`, `/effort` | Change the agent’s settings |
| `/copy`, `/copy code` | Copy the last answer, or only its code |
| `/details` | Model, tokens and cost, when the agent reports them |
| `/new` | Start again |

Type `/` to see all of them.

## Keep typing while it works

Press Enter to queue a follow-up. Up to eight can wait. `/queue list` shows them, and you can change the order, edit or remove one.

## Save a conversation

Conversations stay in memory until you save them:

```text
/save-chat shipping
/resume shipping
```

A saved conversation is plain text on your computer, in a private folder. It can quote parts of your code.
