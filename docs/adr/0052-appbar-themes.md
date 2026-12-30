# 0052 App bar `<appbar>` and selectable styles

Status: accepted [U] · 2026-12-20

## Context

Applications on sform (the demo, slogic programs) should look the same: application name and version, the signed-in
person, style selection and closing the application always in the same place. Until now styles existed only in the
demo (`cmd/sformdemo/themes.css`), and they were chosen from a list on the `/play` page. SLOGIC asked for a style
switch.

## Decision

1. **[U] Element `<appbar>`** (Michał, 2026-12-20; rejected `titlebar`, which describes the look and is confused with
   the system window bar, and `systembar`, which is confused with the operating system bar). It stands at the very
   top of the form (group `@top`, like `<menu>` and `<toolbar>`), at most once, usually in the main window.
2. **[U] Name and version always, on the left, with nothing written in the file:** `App.Name`, `App.Version` and
   the short commit hash that `go build` records in the binary (with `+` when the tree had changes outside the
   commit; `go run` does not record it). Written as „Faktury 1.0 [af35]”: the commit in square brackets, 4
   characters, `+` inside the brackets (Michał via SLOGIC, 2026-12-20; earlier 7 characters after a dot). Commits
   come out more often than versions, hence the short hash next to the version. Rejected: separate elements
   `<appname/>`, `<appversion/>` (a bar without a name makes no sense).
3. **[U] On the right, the elements written by the author**, in the author's order, each at most once:
   - `<user/>`: the person according to `App.User(owner)`; without it the element shows nothing;
   - `<themes/>`: style selection;
   - `<close/>`: closing the application.
4. **[U] Styles in the library** (`assets/themes.css`, part of `Stylesheet`): light, dark, coffee, rainy, storm,
   graphite, laboratory, and an empty name is the default look following the system setting. `Themes(lang)` gives
   the names with captions. Fonts not present in the system are added by the program through `App.CSS` (the demo
   has them in `fonts/`).
5. **[U] Style selection is in `<themes/>`**, not in the header of every window. This changes the earlier agreed
   variant A: one place in all applications. `App.Themes` limits the list (empty: all built-in ones and the
   program's styles from `App.CSS` by name), `App.Theme` is the default and is always on the list.
6. **[P] The choice applies to all of the user's windows:** the page switches at once, the program only remembers it
   (`App` in memory, and with `App.Settings` under the key `~app`, so also after a restart). A style not on the list
   is ignored.
6a. **[U] Equal-width digits in tables in every style** (Michał, 2026-12-20): number and date cells have
   `tabular-nums` and the font from `--sf-figures` (by default the style's font). Measurement in Chrome on macOS
   (width of „1111111111” and „8888888888” at 16 px): equal in the system, light, dark, storm, graphite, laboratory
   and rainy (Optima) styles; unequal in coffee (Georgia: 68.8 and 95.4 px, old-style figures). Coffee therefore
   gets the system font's digits, and rainy gets Segoe UI after Optima instead of Candara, whose digits cannot be
   checked on a Mac. Text in tables stays in the style's font.
6b. **[U] The bar is stuck to the very top of the page, across its full width** (Michał via SLOGIC, 2026-12-20),
   also in a modal window: there it stands above the grey background, not in the small window. The page makes room
   for it at the top (`position: fixed`, `--sf-appbar-height`).
7. **[P] Closing** closes all of the user's windows (`CloseOwner`), calls `App.Quit(owner)` in its own goroutine
   (a program on the user's machine can e.g. stop the server) and leads to the page `~closed/` with a message and a
   button that opens the application again. No question about unsaved data (for later).
8. **[P] Closing together with the window: `App.QuitCloses`** (SLOGIC request after Michał's test in window mode,
   2026-12-21). In a desktop program (an `--app` window, the process ends after closing) the page `~closed/` with a
   return button leads to a program that will soon be gone. With the option, the response to `quit` gives no
   address but tells the page to close the window (`window.close()`); when the window is still there after 300 ms,
   the page shows, instead of the form, the application name and the text „Aplikacja została zamknięta. Możesz
   zamknąć to okno.” ("The application has been closed. You can close this window."), with no button and no further
   requests (it already has the stylesheet), so the program can end right after the response. The browser lets a
   script close only a window with one history entry (Chrome `--app`: after three navigations `window.close()` did
   not work), so with this option the page moves between forms through `location.replace` (`data-sf-replace`).
   Without the option nothing changes. Rejected: a separate closing page with a script (a second request to a
   program that is ending).
9. **[P] Confirmation question before closing** (Michał's request via SLOGIC, 2026-12-21; it closes "no question
   about unsaved data" from point 7 only in the sense that the author can ask): `<close>` accepts `confirm`,
   `confirmskip`, `confirmanswers`, `confirmyes`, `confirmno` like a button (ADR 0040), with the same window and the
   same default refusal. Consent closes the application already in the response event of the question window (the
   `answered` hook of the library window), so the response with the move to `~closed/` or with closing the window
   (`QuitCloses`) goes to the page of the question window, and the form that asked is no longer loaded (otherwise
   its page would race with closing the windows). Permanent consent is saved before `App.Quit`. The consent key does
   not contain the form name (`~appbar…`): the bar stands in many forms, and one application closes.

## Consequences

`sform/appbar.go`, `sform/theme.go`, `assets/appbar.*`, `assets/themes.css`; fields `App.Name`, `Version`, `User`,
`Quit`, `QuitCloses`, `Themes`; `Themes(lang)`; requirement CTL-055; gallery `21-menu` and the demo main window. The
demo takes the list of styles from the library.
