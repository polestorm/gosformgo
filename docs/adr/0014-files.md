# 0014 Attachments: `<files>`

Status: accepted in part [U], the rest [P] to be confirmed · 2026-12-15

## Context

`<file>` (ADR 0009) accepts one file. QMS records (nonconformity, complaint, certificate) have a list of files
that have to be added, opened and removed.

## Decision

1. **[U] A separate control `<files>`**, next to `<file>`:

   ```xml
   <files name="Attachments" label="Załączniki" accept="pdf,png,jpg" onchange="AttachmentsChange"/>
   ```

2. **[P] On the program side `sform.Files`** with the list `Items []Attachment`. A file added by the user has its
   content in `Data`. A file kept elsewhere the program describes through `Name`, `Size` and `Load`; we read the
   content only when the user opens it. The library writes nothing to disk.
3. **[P] Several files at once**, sent one by one; the limit `MaxUpload` applies to each separately. A file of the
   wrong kind does not hinder the others, and the reason for the refusal stays until the next choice. `onchange` is
   called after each accepted and each removed file.
4. **[P] Opening** in a new tab: PDF, raster images and plain text are shown by the browser, every other
   file (also HTML and SVG, which may contain a script) is downloaded. The address `file?name=…&i=…` works only for
   the list the form is showing right now. It does not require a token, just like the form page itself: it changes
   nothing, and a foreign page will not read the response.
5. **[P] Read only** (`readonly`): files can be opened, they cannot be added or removed.
6. **[U] Removing without asking** (Michał, 2026-12-18). The page gives the number and name of the file, so when the
   program changed the list in the meantime, a different file will not disappear. Removal concerns the list in the
   program's memory; the program decides about the storage (disk, database) when saving the form. A confirmation
   question before removing is switched on by `confirmdelete="…"` (ADR 0040).

## What is not there

- dragging files onto the form, thumbnails, description and order of files;
- the attribute `required` (the program checks how many files are needed);
- a limit on the total size of the list: files added by the user lie in the program's memory.
