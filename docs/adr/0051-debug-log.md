# 0051 Debug log: `<debug>`

Status: accepted [U] · 2026-12-20

## Context

Michał wants to mark a place in the form where the program (above all slogic) appends debug lines in the
development build, with the look of a terminal screen.

## Decision

1. **[U] Element `<debug lines="N"/>`** (Michał, 2026-12-20): it names the function, not the look; `lines` is the
   height in lines of text, like `lines` of a text field (default 8). At most one in a form, without a name and
   without a value for the program.
2. **[U] Visible only with debugging turned on** (variant A): `App.Debug = true` in the program, and always in the
   preview (`Preview`). Without it the element is not on the page and takes no space, so the same file serves the
   development and production builds. Rejected: always visible (it would have to be removed before a release) and a
   panel added by itself to windows without `<debug>` (a look the window did not ask for).
3. **[U] The program writes through `Window.Debug(text)`**: each line of text is a log line, the window keeps the
   last 500; with debugging off nothing happens. The log has its own lock, so it can also be written outside an
   event; the lines appear with the response to the next event.
4. **[P] Look in the HTML renderer:** dark background, green monospaced text, the same in every theme, so that the
   log is not confused with content; scrolling to the last line; `role="log"`. The text renderer draws the header
   and the last lines. The preview writes procedure calls to the log.

5. **[U] Collapsible to one line** (Michał, 2026-12-20): the header „Dziennik debugowania” ("Debug log") collapses
   and expands the log like a collapsible group (`<details>`, the `open` mechanism, ADR 0023); collapsed, it is one
   line with the last entry. The window remembers the state across later events; at start the log is expanded.

## Consequences

`sform/debug.go`, `assets/debug.css`, `assets/debug.js`; `App.Debug`, `Window.Debug`; requirement CTL-054; gallery
`34-events`.
