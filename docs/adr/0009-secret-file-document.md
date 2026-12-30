# 0009 Password, file choice and longer text

Status: **proposal done in the prototype** · 2026-12-15 (step 3 of the plan from ADR 0001; Claude proposed the
details, the owner has not confirmed them yet)

Three of the five things the ksefbridge settings and certificate screens need. Transitions between
forms and the progress of a long operation wait for a decision (`open-questions.md`).

## Decisions

1. **[P] A password is an option of the `edit` field:** `<edit secret="true">`, not a separate element (ADR 0004: an
   option that changes behaviour is an attribute). On the program side a plain `sform.Edit`.
2. **[P] The password does not return to the page.** The renderer never writes out the value of such a field; when
   the program has one, the field gets a marker and dots in the placeholder. The page does not send back an empty
   field with the marker, so replacing the element erases nothing; when the user touches the field, what they typed
   counts (also empty text).
3. **[P] File choice is the element `<file>`** with an optional `accept="crt,cer,pem"` (extensions without dots).
   On the program side `sform.File` with the fields `Name` (the name only, without a path) and `Data`, and `Clear()`
   and `Empty()`.
4. **[P] The file goes to the program right after it is chosen**, in the same request as the change event, and calls
   `onchange`. The library writes nothing to disk. The limit is `sform.MaxUpload` (32 MiB).
5. **[P] The program checks the list of extensions**, not only the browser's choice window: a file of another type
   is not accepted, and the control gets a library message. A hidden, disabled or read-only control
   will not accept a file. `<file>` cannot stand in a grid column.
6. **[P] Longer text is `<note as="document">`:** it keeps line breaks and indentation (the common indentation
   from the form file is stripped), scrolls in its own field and is reachable from the keyboard. The content may
   be given by the program (`Note.Text`). No markup: it is text, not HTML.
7. **[P] The page script has element fragments**, like the style sheet: the core exposes `window.sform` (`send`,
   the hook points `values` and `applied`), and the grid and the file have their own files. This closes the
   exception from K7.

## What this does not cover

- There is no upload progress bar and no choice of several files.
- `<note as="document">` knows no headings, lists or links.
- The password is plain text in the program's memory (`Edit.Value`); where to keep it further is up to the program.
