# Reading Markdown in Ferro TUI

Chat, side-by-side agent replies and Mod results render Markdown automatically. Try asking both agents to compare two approaches in a table with a short code example. Drag the divider toward one reply. Its table switches to labeled records when the columns no longer fit.

## Reading a stream

Chat and agent panes follow the latest message. Page Up or scroll the mouse wheel to read earlier lines. Each pane tracks its own position by logical line and terminal cell as new text arrives or the pane resizes. Page Down to the end to follow the stream again. Esc can cancel an active request.

A partial reply can change appearance as a closing delimiter arrives. An interrupted response carries an **Incomplete** label. Mod results open at the top.

## Supported formatting

- Headings, bold and italic text, ordered and unordered lists, quotations and horizontal rules use the terminal palette.
- Inline code and code blocks preserve literal punctuation. Fences can carry a language label. A `diff` fence highlights added and removed lines.
- Links show their destination. Images show their description and destination. HTML appears as text. Ferro never fetches images, follows links or runs embedded content while drawing a reply.
- Tables use GitHub-style pipe syntax. Wide panes preserve column alignment. Narrow panes repeat the headers as field labels for each record.

Goldmark parses Markdown locally. The renderer draws styled terminal cells with tcell and wraps by grapheme width. It masks control and bidirectional formatting characters, including characters introduced by HTML entities.

## Source and review

Formatting affects the display only. The conversation keeps the provider text for follow-up questions and handoffs. User messages, source files, tool output and review screens stay literal. Chat summarizes recognized action and layout proposals. Agent replies and Mod results cannot stage an edit or execute a command through Markdown.

Very large or complex replies fall back to plain text. The renderer limits Markdown parsing to 128 KiB and 4,096 newline characters, bounds repeated table labels and link destinations, and checks unusually dense markup before parsing. You can still read the original text.
