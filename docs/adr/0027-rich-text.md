# 0027 Writing in the finished text

Status: direction accepted (Michał, 2026-12-16), prototype, details [P]

## Context

The field from ADR 0025 shows the markdown source, and the preview is read-only. Formatting in the preview would
require a table of cursor positions in the source and in the result, reconciled after every change.

## Decision

1. **[U] A second control next to the current one**: by default the formatted text is visible, and the source (and
   editing it) is on request. The current field stays unchanged.
2. **[P] The program chooses the editor** (`App.RichText`, off by default), not the file. `format="markdown"` says what
   kind of text it is, and in both cases the program gets markdown.
3. **[P] The document is the truth, not the source.** The page holds a list of blocks and characters with emphasis,
   keys change it, and the view is drawn from it. Thanks to this the position table is not needed, the behaviour does
   not depend on the browser, and Undo is the previous list.
4. **[P] Conversion in both directions is only in Go** (`internal/mdedit`, with no dependency on sform, a candidate for
   a separate library). The page receives and sends back the document.
5. **[P] An untouched block comes back character for character**, because it carries its source. A changed list is
   written as a whole. A changed block is written uniformly: `**`, `*`, `~~`, `-`, `#`.
6. **[P] What the editor cannot do, it does not touch**: a table, a quote, a code block made only by indentation, HTML,
   a footnote, an image, a link with a definition and a paragraph longer than 20,000 characters are a frame that can be
   moved through the source or deleted with two presses.
7. **[P] Writing is checked by reading.** When no way of writing reproduces a cluster of emphasis, the emphasis is
   lost, never the text.
8. **[P] Typing shortcuts**: `- `, `1. `, `[] ` and `# ` at the start of a paragraph; Tab and Shift+Tab change the list
   level, and outside a list they move to the neighbouring field.
9. **[U] Selecting several lines and "Kod" (Code) gives one block** (Michał, 2026-12-16), and in a single line an
   ordinary emphasis. [P] There is no emphasis in the block, Enter repeats the indentation, Tab indents, and Enter on an
   empty last line exits. The info string after the fence characters (language) stays; it is changed in the source.
   ```` ```go ```` and Enter also start a block.
10. **[U] A refusal has a reason** (Michał, 2026-12-16): when a button cannot do anything, the editor says why and
    highlights the frame that is in the way. [P] The reason stands on the bottom edge of the field, so that the text
    does not jump, and disappears at the next move.
11. **[U] Pasting from Word, a spreadsheet and web pages keeps the structure** (Michał, 2026-12-16): headings (deeper
    than 6 as 6), lists with levels, emphasis, `http`, `https` and `mailto` links, tables. Colours, typefaces and
    underlines disappear without a message, and the editor reports skipped images and comments and changed numbering
    in the place from point 10. The rules are the same as in `godocxgo`, the code is not: the clipboard carries HTML,
    not DOCX. Ctrl+Shift+V pastes plain text.
    [P] A script (`richpaste.js`) reads the HTML in a document that does not run scripts; only editor blocks reach the
    page. A table is a separate kind of block (`table`), because Go converts it to markdown (point 4); after being read
    from the source it is a frame like any other. A table with one cell or with a table inside is page layout, and its
    content is kept. Text deleted in Word's tracked changes does not get in.
12. **[U] The editor library, when it is created, will be named `gomdeditgo`** (Michał, 2026-12-16).
13. **[U] Links are created in a dialog** (Michał, 2026-12-16): a button or Ctrl+K, fields "Tekst" (Text) and "Adres"
    (Address), on an existing link also "Usuń" (Remove). An address pasted onto selected text makes it a link.
    [P] Without a selection it takes the word under the cursor, and inside a link the whole link. The editor adds a
    missing `https://` and `mailto:`; it accepts only `http`, `https` and `mailto`, and for others it gives a reason. A
    relative address from the source stays until somebody changes it, and the link title always stays. A link does not
    extend beyond one paragraph.
14. **[U] Blocks are recognised by the algorithm from the CommonMark specification** (Michał, 2026-12-16), instead of
    rules guessing where a list ends. [P] Two steps: `blocks.go` reads line by line with a list of open blocks and
    produces a tree with line ranges, and `parse.go` decides which of these the editor can change. Blocks that can be
    read but whose neighbourhood could not be written also stay unchanged: a list before an indented block, two lists
    separated only by a change of marker, a paragraph right above a table. We do not expand a footnote definition,
    because not every reader knows it. A document nested deeper than 100 levels stays untouched as a whole.

## What the prototype does not cover

- Creating a quote, a code block inside a list item, pasting images and dropping DOCX files.
- Colouring code blocks (postponed, a rare need; the program would plug in the colours, like the converter).
- Dragging text with the mouse, moving the cursor when switching to the source, on-screen keyboards (not checked).
- Two lists of the same kind separated only by an empty paragraph merge into one after writing, and markdown does not
  know an empty task.

## What will decide what comes next

Michał's assessment of whether the keys behave reliably. Safari is not a condition; the main audience is probably
Windows users. If the trial goes badly, the field from ADR 0025 stays.
