# 0025 Text field with formatting

Status: direction accepted (Michał, 2026-12-16), details [P]

## Context

A description of a nonconformity or a procedure needs lists, emphasis and links. `<note format="markdown">` (ADR 0021)
already shows them; writing was missing.

## Decision

1. **[U] An option of the field, not a new element**: `<edit lines="8" format="markdown">`. The program gets the
   markdown source, that is, plain text. `<note format="markdown">` will show the same text.
2. **[U] Stage 1 is a field with the source, a toolbar and a preview.** Editing directly in the formatted text is
   stage 2 and a separate library (proposed name: `gomdeditgo`). The form file and saved data will not change then.
3. **[U] No underline and no alignment**: markdown has no notation for them, and they are look, not meaning.
4. **[P] Toolbar**: heading (two levels), bold, italic, strikethrough, three kinds of lists, quote, code, link.
   A second press removes the marker. Shortcuts Ctrl/⌘ B, I and K. Enter continues a list and a quote, and on an empty
   item ends them. Undo works as in ordinary typing. Tab moves to the next control, so it does not indent.
5. **[P] The program draws the preview**, with the converter from `App.Markdown`, so it looks exactly like the note.
   The form instance remembers that the preview is on, like an open tab (ADR 0023), but without the pin.
6. **[P] A read-only field shows the finished text**, without the toolbar.
7. **[P] Only in a multi-line field**: a single-line field, a secret field and a grid cell are a file error.
8. **[P] The toolbar icons are our own** (`markdown.go`) and do not belong to the meanings of the `icon` attribute,
   because nobody names form buttons with them.

## What this does not cover

- A table button, images and pasting with formatting preserved (pasted text is plain text).
- `maxlength` counts the characters of the source, markers included.
