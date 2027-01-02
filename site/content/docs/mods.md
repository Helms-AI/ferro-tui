# Make a Mod

A Mod is a small pane you design yourself, with its own fields and actions.

## Create one

Type this in Chat:

```text
Create a mod called Project Checks. Put it in a new Quality menu.
```

A wizard asks for:

1. **A name.** It suggests a folder from it.
2. **A template.** **Project checks**, **Greeting** and **Formatted report** work without an agent. With one, you can describe your own form.
3. **A folder** for your Mods.
4. **A menu** and the place in it.

Look at the proposed file, then press Enter. The Mod opens in a new pane.

## Use it

Use ↑ and ↓ to select a field or an action, and Enter to run it. In Project Checks, type part of an error in **Filter diagnostics** to see only the errors that contain it.

Open it again with `/mod project-checks`.

## Change it

1. Press **Ctrl+E** to edit the file behind it.
2. Press **Ctrl+S** to save. The pane reloads and keeps what you typed.

If the file has a mistake, the last good version stays on screen until you fix it.

## Use one someone else made

Press **F9** and choose **Load from folder**. A Mod that runs a program asks for your approval first. Only load Mods you trust.

## Manage them

**F9**, then the Mod’s name, lets you move, edit, turn off or remove it. Removing a Mod leaves its files where they are. The [manifest reference](https://github.com/Helms-AI/ferro-tui/blob/main/docs/MODS-FORMAT.md) lists every field.
