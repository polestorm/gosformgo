# 0010 Program with many forms, modal windows, progress and themes

Status: **accepted as to direction** · 2026-12-15 (Michał: transitions yes, modal windows too, because the library is
not written for ksefbridge; progress yes; Claude proposed the details below)

## Decisions

1. **[U] The program has a list of forms** (`sform.App`, the equivalent of `Application.CreateForm`): `app.Add(form,
   target)`; the first form added is the main one. Each form is created once and keeps its state.
   `app.Handler()` exposes the forms under their names.
2. **[P] Access to the window is given by a field of type `sform.Window`** in the form structure (filled by `Bind`):
   `Open(name)` like `Show`, `ShowModal(name) string`, `Close()`, `CloseWith(result)`. The form file does not know
   about it: opening windows is program logic, not a description of the form.
3. **[U] The modal window is in the MVP.** `ShowModal` suspends the procedure until the window closes and returns its
   result, as in Delphi. The form underneath is unavailable during that time: its address leads to the modal window,
   and events are rejected. [P] The result is text (`"yes"`), not a numeric constant.
4. **[U] A modal window is a separate page** (Michał's decision of 2026-12-18: it stays, because the same tab, simpler
   and safer code) looking like a card on a darkened background, not an overlay over the form.
   Reason: one principle (one form = one page), without a second tree in the document. An overlay may
   replace this later without changing the API.
5. **[U] Progress is the element `<progress name="…" label="…">`** and the type `sform.Progress`: `Start(max, text)`,
   `Report(value, text)`, `Done()`, `Cancelled()`. The page asks the program for the intermediate state every 0.3 s
   while the event lasts; „Przerwij” ("Stop") sets a flag, and the procedure decides about stopping.
6. **[P] A page opened during a procedure** (e.g. after closing a modal window, when the procedure keeps working)
   gets the intermediate state at once and asks for the final one by itself.
7. **[P] Themes: one set of variables, no theme classes on controls.** Everything the renderer draws
   has classes with the prefix `sf-` and takes colours, radii, spacing and typeface from the variables `--sf-*`.
   `App.Theme` becomes the page attribute `data-sf-theme`, and `App.CSS` appends the program's style sheet, in which
   a theme overrides the variables (`[data-sf-theme="coffee"] { --sf-accent: … }`). The form file still knows no
   appearance.
8. **[U] Typefaces are built into the program, never fetched from Google servers** (2026-12-16): the page allows no
   external resources, and the program is to work without a network. The library contains no typefaces; the program
   provides them through `App.CSS` and its own address. The demonstration has 13 typefaces to choose from
   (`cmd/sformdemo/fonts.go`, `/play/fonts/`). Since 2026-12-25 the typefaces lie in the package `sform/styles`
   together with the styles that use them (ADR 0066); the core still does not contain them. [P] The default style
   stays with the system font.
9. **[U] Disabled must be visible in every theme** (Michał, 2026-12-16). [P] The whole field fades together with its
    label, and the control loses its background; the colour is computed from the theme (`--sf-off`, `--sf-off-line`),
    so the theme does not have to give it. "Read only" is a different state: the text is normal, because that is
    what the field is for, only the background changes. The hint (`hint`) does not fade, because it often says why
    the field is disabled.

10. **[U] Window over an image of the form as an opt-in in the program** (Michał, 2026-12-23: „może chciałbym to jako
    opt-in? w programie” – "maybe I would like this as an opt-in? in the program"). `App.ModalOverForm = true` places
    the modal window over a still image of the form that opened it, under a light shade, like the STUDIO windows; by
    default the grey page from point 4 stays. The switch is in the program, not in the sform file, because it is the
    appearance of the whole application (ADR 0002). [P] Implementation details:
    - the principle from point 4 stays: only the window's form is live. The image is a separate document
      (`<iframe src="backdrop">` with `inert`, without a script, `script-src 'none'`), so the names and fields of the
      two forms do not mix;
    - the image shows the state at the moment the window opened, with what the user typed (the same state the page
      gets after the window closes while the procedure keeps working, point 6). Changes the procedure makes in the
      form while the window is open are visible only after it closes; scrolling of the page underneath is not
      carried over;
    - no browser `<dialog>`: Esc, focus and closing stay with the program, because `<dialog>` closes by
      itself (with several Esc in a row Chrome bypasses the interception), places the cursor by itself and covers
      control popups attached to the page (the date popup);
    - the theme sets the strength of the shade with the variable `--sf-modal-shade` (default 0.35); the text renderer
      and printing ignore the switch. A window opened from a window has the image of that window as a card below it.
    Requirement CTL-072, test `TestModalOverForm`; enabled in `cmd/sformdemo`, the flag `-modal-over-form=false`
    restores the grey page for comparison.

11. **[U] A page without a script says so** (Michał, 2026-12-23, after a trial with NoScript in Firefox: „pewne funkcje
    nie działają” – "some functions do not work"). Without a script the form is drawn, but no event reaches the
    program, so buttons silently do nothing. [P] The page arrives with the marker `data-sf-noscript` on `<html>`,
    and `sform.js` removes it as its first action; while it is there, the style sheet shows a bar with the message
    `no-script` and fades the form. Instead of `<noscript>`, because it also covers a script that is allowed but
    not loaded, and does not require a style in the page content, which the policy `default-src 'self'` does not
    let through. Requirement CTL-073, test `TestNoScriptNotice`.

## What this does not cover

- Several users at once: the form state is one per process (open question "sessions").
- Several modal windows on top of each other were not checked.
- A theme does not change the layout; changing the theme during work requires refreshing the page.
