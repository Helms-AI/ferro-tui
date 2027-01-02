# Review a change

An agent proposes a change, and you decide which parts to save.

## Choose how much to allow

Press **F5** and choose **Edit policy**.

| Policy | What happens |
|---|---|
| Read only | The agent can’t propose edits |
| Review | You look at each change first. This is the normal setting |
| Auto edit | Changes are saved at once, for this session only |

After a restart, Auto edit is off again.

## Look at a proposal

1. Press **F6**.
2. Use ← and → to go through the parts of the change. Press Space to leave one out.
3. Press **p** to preview the finished file.
4. Press Enter, then **y** to save. Press **d** to discard it.

Then press **Ctrl+T** to check the project.

## Undo

Type `/undo` in Chat to take back the last change. There is one step of undo, and it lasts until you quit. If the file changed in the meantime, Ferro TUI stops and leaves it alone.

## What a proposal can’t do

A proposal can change one existing `.ferro` file. It can’t create or delete files, follow links, or touch hidden files. If the file changed after the proposal was made, the proposal is refused.
