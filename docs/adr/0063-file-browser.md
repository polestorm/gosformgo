# 0063 Own file and folder chooser window (survey, postponed)

Status: **postponed** (Michał, 2026-12-22: „zapisz ADR i jeżeli nam to nie potrzeba dziś, to odłóżmy” – "write the ADR
and if we do not need it today, let us postpone it"). Claude's survey, all of it **[P]**; we come back when a program
needs to choose files it provides itself (e.g. STUDIO in the hosted version, a desktop program working on the disk).

## Context

Michał (2026-12-22): is it worth having a file and folder chooser window independent of the system and of whether the
program runs on a server or on a computer, something between Finder and Windows Explorer, with adapters to systems and
environments, so that applications have it uniform and repeatable.

## Two different cases

1. **A file from the user's computer in the browser.** The browser lets a file from the user's disk be chosen only
   through the system window (`<input type="file">`, in Chrome also the File System Access API, also through the
   system window). This is a browser protection that cannot be replaced. Here today's `<file>` and `<files>` stay
   (ADR 0009, 0014).
2. **Files provided by the program**: a project folder on the server, attachments in a database, a zip archive, and in
   the desktop version an ordinary disk (the server is the same machine). Here an own window makes sense, and this ADR
   is about that.

## Proposal

- **A library window**, drawn like every dialog window (ADR 0022, model: `lookup_browse.go`): breadcrumb path, list or
  tiles, sorting by name, date and size, type filter (`accept` as in `<file>`), preview of the selected file through
  `<viewer>` (ADR 0032), keyboard as in Explorer (arrows, Enter enters a folder, Backspace goes back, typing jumps to a
  name). The same in HTML and in the text renderer, the same result to the byte (K2).
- **Switched on by an attribute** on `<file>` and `<files>`, e.g. `browse="program"` (name to be decided); without it
  the system window as today. A folder-only variant: a separate value or attribute (`pick="folder"`).
- **The reading adapters are `io/fs.FS`** from the standard library, so the core stays without dependencies (K8): the
  disk through `os.DirFS` with the `os.Root` boundary (no way out of the given folder), embedded files (`embed`), zip
  (`zip.Reader`). The program gives the source through `App` or a control field (e.g. `File.Source fs.FS`).
- **Writing** („Zapisz jako” – "Save as", new folder, rename) needs its own small interface next to `fs.FS`; database
  and cloud adapters are written by the program, not the core.
- **Security**: in the hosted version the user sees only what the program gives them (e.g. their project), not the
  server disk; paths from the browser are only names inside the source, checked by `fs.ValidPath` and `os.Root`.

## To be decided when we come back

1. Whether the window only chooses, or also saves (the name of a new file, overwriting with a question, ADR 0040).
2. One window for files and folders, or two modes.
3. The name of the attribute switching from the system window to the program window.
4. Whether the result is a name in the source (a path), or the file content at once as in today's `<file>`.

## Cost

A large control, comparable to `<grid>` and `<tree>` together; part of it (list, columns, keyboard) can be taken from
existing controls.
