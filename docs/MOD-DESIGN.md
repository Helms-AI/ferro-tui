# Designing a Mod with an assistant

Type `Create a mod called Release Notes. Put it in a new Quality menu` in Chat. Ferro opens the six-step wizard and fills in **Release Notes** and **Quality**. The three local templates work offline. Opening the wizard sends nothing to a provider.

## Ask for a custom form

1. Confirm the name. At **Template**, choose **Design with** followed by the active assistant’s name. This option appears when Ferro has a provider selected and available.
2. Edit the description. Ctrl+U clears the field. Try `Collect a release title, a Ready or Blocked status, and notes. Format a short Markdown update.`
3. Press Enter to preview the full request, including Ferro’s instructions and the description. Use Page Down to read it. Esc returns to editing. **Enter sends the preview** to the named provider.
4. Esc cancels generation and keeps your description. If the provider fails or returns an invalid form, revise the text and preview it again. Esc from the description returns to the template list.
5. After a valid response, choose the folder, menu and position. Ferro remembers the folder after you create the Mod.
6. Review the destination and the proposed `mod.json`. Use Page Down to inspect the entire manifest. Press Enter to create and register the Mod, or Esc to go back. Ctrl+E opens the installed manifest in the editor. Ctrl+S validates, saves and reloads it.

## What is shared

Ferro launches a separate provider request in a temporary empty directory. The prompt includes the fixed form schema and the editable description. Ferro omits conversation history, attachments, project contents and wizard settings. Anything you leave in the description is shared, including text copied from your initial message.

The provider may supply a title, one to twelve validated fields, a Markdown template and a button label. Fields support text, toggles and selection lists. Ferro generates a single `render` command. The provider cannot choose an executable, permissions, a destination path or menu placement. The resulting Mod works with every provider through the same local rendering path.
