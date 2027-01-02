# Arrange the panes

Move, split and resize panes, then save the arrangement under a name.

![Ferro TUI with files on the left, source on the right and a conversation below it](/images/project.avif)

## With the mouse

- **Move.** Drag a pane by its title. Drop it on an edge of another pane to place it there, or in the centre to swap the two.
- **Resize.** Drag the divider. Double-click it to make both sides equal.

Press Esc during a drag to cancel it.

## With the keyboard

Press **Ctrl+P** and choose **Dock left**, **Dock right**, **Dock above**, **Dock below** or **Swap with a pane**. Tab goes through the possible places and Enter confirms.

## Save it

**Ctrl+P**, then **Save layout as**. In Chat, `/save NAME` does the same and `/load NAME` brings it back. To start with your layout each time, choose it in **F5**, **Startup view**.

## Ask for a layout

With an assistant connected, describe what you want in Chat:

```text
/layout put chat on the left and a panel with check, test and contrast actions on the right
```

The result is a proposal. Press **F6** to look at it, then Enter and **y** to use it. **Ctrl+P**, **Undo generated layout** takes you back once.

A layout can only use the built-in panes and public actions. It can’t start programs by itself.
