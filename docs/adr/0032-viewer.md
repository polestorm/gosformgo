# 0032 File viewer

Status: direction accepted (Michał, 2026-12-16), details [P]

## Context

Attachments (ADR 0014) open in a new browser tab. When assessing evidence or copying from a scan, the file and the
fields must be visible together.

## Decision

1. **[U] A separate element `<viewer>`**, not an option of `<files>`: the form author decides where the viewer stands.
   With `from="Name"` it shows a file from `<files>` or `<file>`; without `from` the program supplies the file in
   `Viewer.File`.
2. **[U] The browser draws PDF** in a frame on the page (the `object` element). An own viewer would mean a large
   third-party library or our own PDF interpreter. The price: the toolbar looks different in each browser and does not
   follow the theme, and the program does not know which page somebody is reading. A browser without a PDF viewer shows
   a replacement sentence; the buttons "Otwórz" (Open) and "Pobierz" (Download) are always there.
3. **[P] The control shows an image**: fitted to the field, at full size with scrolling, and with rotation by 90°.
   Rotation does not change the file. Text is in an `iframe` frame with `sandbox`. Other files, also HTML, which may
   contain a script, can only be downloaded.
   **SVG** (since 2026-12-27, at SLOGIC's request) is shown like an image, in `<img>`, where a script from the file
   does not run. Opened directly at its own address it gets the header `Content-Security-Policy: default-src 'none';
   style-src 'unsafe-inline'; sandbox`: no script, no external resources, in a separate origin. PDF does not get this
   header, because `sandbox` would stop the PDF viewer.
4. **[P] Clicking a name in the list shows the file alongside.** With Ctrl, Cmd or Shift, and also when the viewer is in
   a closed tab, a browser tab opens as before. At the start the first file is visible; when the shown file disappears
   from the list, the first one returns.
5. **[P] The file address has a number that grows with each change of the file.** A change of another field does not
   reload the viewer, and an old address will not serve a different file. Files from `Load` are distinguished by name
   and size.

## What this does not cover

- Marking and notes on the document, thumbnails, comparing files, Word documents.
- Our own PDF drawing. Should it ever be needed, the question lies in `open-questions.md`.
